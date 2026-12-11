# Authentication

Only commands that need your account require an access token. Public media search and detail lookups can run without one; pulling, pushing, and syncing your lists require sign-in.

## Set up an AniList application

1. Create an application in AniList's developer settings.
2. Set its redirect URL to `https://anilist.co/api/v2/oauth/pin`.
3. Release builds include Chibi's configured OAuth client ID and client secret. These are compiled into the executable and can be extracted, so treat the client secret as public. Source builds default to empty credentials; provide your own in Chibi's `config.toml` when building from source:

   ```toml
   client_id = "YOUR_CLIENT_ID"
   client_secret = "YOUR_CLIENT_SECRET"
   ```

Values in `config.toml` override the release defaults. Keep your access token private.

## Sign in

```sh
chibi auth login
```

Chibi prints an authorization URL and waits for the code. Open the URL in a browser, approve access, then copy the code from the AniList page. You can paste either the code itself or the full redirect URL. Chibi exchanges it for a token and stores that token in the private user config.

Check local auth state without making a request:

```sh
chibi auth status
```

This confirms that a token is configured, but does not check whether AniList still accepts it. Sign out by removing the saved token:

```sh
chibi auth logout
```

## If login fails

For `unsupported_grant_type` or token exchange errors, check that the client ID and secret belong to the same AniList application, the redirect URL matches exactly, and the pasted code came from a fresh authorization attempt. Authorization codes are intended for one exchange; start `chibi auth login` again to get a new one. Chibi reports the server's error details but never prints the client secret or access token.
