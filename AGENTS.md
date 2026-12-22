# Erebor

Erebor provides reusable infrastructure packages for Go projects. Keep busines logic and application wiring in consumers. Start with the package that owns the capability and check its public API before extending it.

## Documentation

- Use the [README](README.md) to find packages and the [Taskfile](Taskfile.yml) for verification commands.
- Consult the [Erebor guides in qwer](https://github.com/charmingruby/qwer/blob/main/docs/erebor/README.md) to find public APIs and when to use them. Update public API documentation alongside the package it describes.

## Skills

Follow the [installation instructions in the qwer README](https://github.com/charmingruby/qwer#install).

| Skill                                                                                               | How to use                                                                                                   |
| --------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| [`erebor-maintain`](https://github.com/charmingruby/qwer/blob/main/skills/erebor-maintain/SKILL.md) | Use to implement or fix reusable infrastructure. Follow its package, compatibility, and verification checks. |
