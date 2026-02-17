namespace ECommerce.Modules.Common;

public sealed class PaginationQuery
{
    private const int MaxPageSize = 100;

    public int PageNumber { get; set; } = 1;
    public int PageSize { get; set; } = 20;
    public string? SortBy { get; set; }
    public string SortDirection { get; set; } = "asc";

    public int ValidPageNumber => PageNumber <= 0 ? 1 : PageNumber;
    public int ValidPageSize => PageSize <= 0 ? 20 : Math.Min(PageSize, MaxPageSize);
}
