package com.ecommerce.inventory.service;

import com.ecommerce.common.event.OrderLineReservation;
import com.ecommerce.inventory.dto.InventoryAdjustRequest;
import com.ecommerce.inventory.dto.InventoryResponse;
import com.ecommerce.inventory.exception.InsufficientStockException;
import com.ecommerce.inventory.exception.InventoryItemNotFoundException;
import com.ecommerce.inventory.mapper.InventoryMapper;
import com.ecommerce.inventory.model.InventoryItem;
import com.ecommerce.inventory.model.ReservationStatus;
import com.ecommerce.inventory.model.StockReservation;
import com.ecommerce.inventory.repository.InventoryRepository;
import com.ecommerce.inventory.repository.StockReservationRepository;
import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class InventoryServiceImpl implements InventoryService {

    private static final Logger LOGGER = LoggerFactory.getLogger(InventoryServiceImpl.class);

    private final InventoryRepository inventoryRepository;
    private final StockReservationRepository stockReservationRepository;
    private final InventoryMapper inventoryMapper;

    public InventoryServiceImpl(
            InventoryRepository inventoryRepository,
            StockReservationRepository stockReservationRepository,
            InventoryMapper inventoryMapper
    ) {
        this.inventoryRepository = inventoryRepository;
        this.stockReservationRepository = stockReservationRepository;
        this.inventoryMapper = inventoryMapper;
    }

    @Override
    @Transactional(readOnly = true)
    public InventoryResponse getByProductId(UUID productId) {
        InventoryItem item = inventoryRepository.findByProductId(productId)
                .orElseThrow(() -> new InventoryItemNotFoundException("Inventory not found for product " + productId));
        return inventoryMapper.toResponse(item);
    }

    @Override
    @Transactional
    public InventoryResponse adjust(UUID productId, InventoryAdjustRequest request) {
        InventoryItem item = inventoryRepository.findByProductId(productId)
                .orElseGet(() -> {
                    InventoryItem created = new InventoryItem();
                    created.setProductId(productId);
                    created.setReservedQty(0);
                    created.setAvailableQty(0);
                    return created;
                });

        int newAvailable = item.getAvailableQty() + request.delta();
        if (newAvailable < item.getReservedQty()) {
            throw new InsufficientStockException("Cannot reduce available quantity below reserved quantity");
        }
        item.setAvailableQty(newAvailable);
        item.setReorderLevel(request.reorderLevel());

        InventoryItem saved = inventoryRepository.save(item);
        LOGGER.info("Adjusted inventory productId={} available={} reserved={}", productId, saved.getAvailableQty(), saved.getReservedQty());
        return inventoryMapper.toResponse(saved);
    }

    @Override
    @Transactional
    public void reserveForOrder(UUID orderId, List<OrderLineReservation> lines) {
        for (OrderLineReservation line : lines) {
            InventoryItem item = inventoryRepository.findByProductId(line.productId())
                    .orElseThrow(() -> new InventoryItemNotFoundException("Inventory not found for product " + line.productId()));

            int freeStock = item.getAvailableQty() - item.getReservedQty();
            if (freeStock < line.quantity()) {
                throw new InsufficientStockException("Insufficient stock for product " + line.productId());
            }
            item.setReservedQty(item.getReservedQty() + line.quantity());
            inventoryRepository.save(item);

            StockReservation reservation = new StockReservation();
            reservation.setOrderId(orderId);
            reservation.setProductId(line.productId());
            reservation.setQuantity(line.quantity());
            reservation.setStatus(ReservationStatus.RESERVED);
            reservation.setExpiresAt(OffsetDateTime.now().plusHours(1));
            stockReservationRepository.save(reservation);
        }
    }

    @Override
    @Transactional
    public void releaseReservation(UUID orderId) {
        List<StockReservation> reservations = stockReservationRepository.findByOrderId(orderId);
        for (StockReservation reservation : reservations) {
            if (reservation.getStatus() == ReservationStatus.RESERVED) {
                InventoryItem item = inventoryRepository.findByProductId(reservation.getProductId())
                        .orElseThrow(() -> new InventoryItemNotFoundException("Inventory not found for product " + reservation.getProductId()));
                item.setReservedQty(Math.max(item.getReservedQty() - reservation.getQuantity(), 0));
                inventoryRepository.save(item);
                reservation.setStatus(ReservationStatus.RELEASED);
                stockReservationRepository.save(reservation);
            }
        }
    }

    @Override
    @Transactional
    public void commitReservation(UUID orderId) {
        List<StockReservation> reservations = stockReservationRepository.findByOrderId(orderId);
        for (StockReservation reservation : reservations) {
            if (reservation.getStatus() == ReservationStatus.RESERVED) {
                InventoryItem item = inventoryRepository.findByProductId(reservation.getProductId())
                        .orElseThrow(() -> new InventoryItemNotFoundException("Inventory not found for product " + reservation.getProductId()));
                item.setReservedQty(Math.max(item.getReservedQty() - reservation.getQuantity(), 0));
                item.setAvailableQty(item.getAvailableQty() - reservation.getQuantity());
                inventoryRepository.save(item);

                reservation.setStatus(ReservationStatus.COMMITTED);
                stockReservationRepository.save(reservation);
            }
        }
    }
}
