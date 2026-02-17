package com.ecommerce.common.util;

import java.util.UUID;

public final class UuidUtils {

    private UuidUtils() {
    }

    public static UUID random() {
        return UUID.randomUUID();
    }
}
