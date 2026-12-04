# ensure-license

Makes sure that the license file of the project has the correct terms and the correct copyright line.

Level: `essential`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The skill compares the text of `LICENSE` with the official [SPDX](https://spdx.org/licenses/) text. It looks for changed terms and for placeholders or wrong years in the copyright line. It does not scan the licenses of dependencies.

## What it fixes

A missing file is created from the official SPDX text. The skill asks you for the license, the holder, and the contact email. It never invents a copyright holder. It never replaces a different license without your explicit approval, because relicensing needs the consent of all copyright holders.

## Example request

"Add an MIT license to this project."

To check without changes, ask the agent to verify only.

## Related

[ensure-readme](ensure-readme.md)
