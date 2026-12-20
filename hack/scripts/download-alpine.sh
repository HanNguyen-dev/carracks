#!/usr/bin/env bash

curl -L https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/alpine-minirootfs-3.25.1-x86_64.tar.gz -o alpine.tar.gz
tar -xzf alpine.tar.gz -C rootfs
rm alpine.tar.gz