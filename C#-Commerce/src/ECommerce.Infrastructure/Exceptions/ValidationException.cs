using System;
using System.Collections.Generic;
using ECommerce.Core.Shared;

namespace ECommerce.Infrastructure.Exceptions;

public sealed class ValidationException : Exception
{
    public ValidationException(IEnumerable<Error> errors)
        : base("Validation failed")
    {
        Errors = errors;
    }

    public IEnumerable<Error> Errors { get; }
}
