#!/bin/bash
# Find all files ending with .sh, then remove the .sh extension and sort in descending order by modification time
find . -type f -name "*.sh" -exec basename {} .sh \; | sort -r