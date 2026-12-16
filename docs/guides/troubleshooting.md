# Troubleshooting

## Common Issues

### Authentication Errors

```log
Error: failed to refresh token: status code 401
```

**Solution**: Check your API token and credentials file.

### Connection Timeouts

```log
Error: context deadline exceeded
```

**Solution**: Check network connectivity, or raise the per-attempt limit with `lightup.WithTimeout`. The default is 30 seconds.

### Base URL Errors

```log
Error: base URL must use https
```

**Solution**: Use an `https://` server URL in `WithBaseURL` or in your credential file. Plain `http://` is accepted only for `localhost` and loopback addresses. Cluster IDs may contain only letters, digits and hyphens.

### Import Errors

```log
Error: cannot find package
```

**Solution**: Run `go mod tidy` to resolve dependencies.

## Debug Output

The client prints nothing by default. To see requests, log them from your own code
or put a proxy in front of the API.

## Getting Help

- Check [Examples](examples.md)
- Review [API Documentation](../reference/api.md)
- Open GitHub issue for bugs
