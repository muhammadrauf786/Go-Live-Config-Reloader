# Security Policy

Supported version: v0.1.0, the initial public release.

The config file contains a live api_key and controls process behaviour, so file permissions and the tool that renders the file are part of the security boundary. Known limits: no validation, so an empty object zeroes the config and an empty key is accepted, unknown fields are ignored, and modification time polling can miss restores with older timestamps. Reload logs never include config values. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction, and never paste a real key.
