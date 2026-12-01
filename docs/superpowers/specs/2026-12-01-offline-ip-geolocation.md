# Offline IP Geolocation Spec

## Goal

Allow operators to look up an agent remote IP's geographic attribution from the GUI without changing the Sliver server or sending target IPs to third-party services.

## Data source

- Use a local MaxMind-compatible `.mmdb` City/Country database chosen by the operator.
- Resolution order: `SLIVER_GUI_GEOIP_DB`, persisted GUI path, otherwise unconfigured.
- Persist the selected path under `~/.sliver-gui/geoip.json` with restrictive permissions.
- No public geolocation API and no server RPC changes.

## Behavior

- `LookupIPLocation` returns country/region/city/codes/latitude/longitude/timezone when present.
- Private, loopback, link-local, multicast, and unspecified IPv4/IPv6 are classified locally without opening the database.
- Missing/invalid database returns actionable setup errors.
- Session/beacon Remote IP exposes a lookup action; selection opens a modal with result and database controls.
- Unexpanded/no database states explain how to obtain GeoLite2 City or DB-IP City Lite and choose the file.
- Full English/Simplified Chinese and async safety.

## Limits

- Database licensing and updates remain the operator's responsibility.
- Country-level databases may return empty region/city.
- Tests use private fixtures/mocked Wails calls; no external lookup.
