```bash
go build -o carracks .

# Run with default flags
sudo ./carracks /bin/sh

# Customize hostname, rootfs, and pass flags to the inner command
sudo ./carracks --hostname=alpine-test --rootfs=./rootfs -- ls -la /
```