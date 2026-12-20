```bash
go build -o carracks .

# Run with default flags
sudo ./carracks /bin/sh

# Customize hostname, rootfs, and pass flags to the inner command
sudo ./carracks --hostname=alpine-test --rootfs=./rootfs -- ls -la /

# Run with memory limit
sudo ./carracks --memory=20 /bin/sh

# Inside the container, allocate ~50 MB of RAM using dd/head:
head -c 50M /dev/zero | tail
```