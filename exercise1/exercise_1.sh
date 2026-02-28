#!/bin/bash

#
#   Bootable Linux via QEMU
#
# In this exercise you are expected to create a shell script that will run in a Linux environment (Ubuntu
# 24.04 is recommended, but any other distro is valid as long as the choice is documented). This shell
# script should create and run an AMD64 Linux system using QEMU that will print “hello world” after
# successful startup. Bonus points for creating an image loadable through firmware rather than using
# QEMU Linux loading features (but not mandatory). The system shouldn’t contain any user/session
# management or prompt for login information to access the filesystem.
# You can use any version/flavor of the Linux kernel. The script can either download and build the kernel
# from source on the host environment or download a publicly available pre-built kernel.
# The script shouldn’t ask for any user input unless superuser privileges are necessary for some
# functionality, therefore any additional information that you require for the script should be available in
# your repository.
# The script should run within the working directory and not consume any other locations on the host filesystem

# ------------------------ EXERCISE STARTS HERE ------------------------ #
# Author: Domenico Nicita
# Context: Tested using Docker image of ubuntu 24.04
# Command: 
#   docker run -it -e "DEBIAN_FRONTEND=noninteractive" -v "./exercise_1.sh:/workdir/exercise_1.sh" ubuntu:24.04
#

# Unforgiving shell behavior. 
# If any error is found, either from pipeline or from a single command, exit with error.
set -euo pipefail

#
#   Global Variables
#
CURR_DIR=$(cd $(dirname $0) && pwd)

# Pre-built kernel location and its checksum
KERNEL_URL="http://os.inf.tu-dresden.de/L4Re/download/Linux-kernel/x86-64/bzImage-6.6.8"
KERNEL_SHA256="719b76f890ed7f71522a38f8e5490520afef2f4c77048f1d3b8e73670d5a0706"

# Pre-built busybox location and its checksum
# Statically-linked version, as we are going to produce a initramfs, the tiniest possible
BUSYBOX_URL="https://busybox.net/downloads/binaries/1.35.0-x86_64-linux-musl/busybox"
BUSYBOX_SHA256="6e123e7f3202a8c1e9b1f94d8941580a25135382b99e8d3e34fb858bba311348"

#
#   Helper functions
#
ensure_cmd_availability() {
    local cmd=${1}
    local apt_package=${2}

    # Check if command is available
    if ! command -v "${cmd}" >/dev/null 2>&1; then
        echo "\"${cmd}\" command not found. Installing from apt..."

        # Check if we are already running as root (e.g. Docker container)
        if [ "$(id -u)" = 0 ]; then
            echo "Root detected!"
            apt update 
            apt-get install -y ${apt_package}
        else
            echo "Non-root detected. Using sudo..."
            sudo apt update 
            sudo apt-get install -y ${apt_package}
        fi
    fi
}

download_with_sha256() {
    local url="${1}"
    local out="${2}"
    local expected_sha256="${3}"
    # If specified, take 4th argument, otherwise try basename from the URL.
    local friendly_name="${4:-$(basename ${url})}"

    echo "Checking \"${friendly_name}\"..."

    # Check if file exists, otherwise download it
    if [ ! -f "${out}" ]; then
        echo "Downloading \"${friendly_name}\"..."
        wget -q "${url}" -O "${out}"
    fi

    # Make sure checksum matches, otherwise remove it tell the user to execute the script again!
    local actual_sha256="$(sha256sum "${out}" | awk '{print $1}')"
    if [ "${actual_sha256}" != "${expected_sha256}" ]; then
        echo "Checksum verification failed for \"${friendly_name}\""
        echo "Expected: \"${expected_sha256}\""
        echo "Actual:   \"${actual_sha256}\""
        echo "Removing the file and please run the script again to download it properly."

        # Remove and exit
        rm -f "${out}"
        exit 1
    fi
}

cleanup () {
    # Remove initramfs only
    # Keep busybox and kernel around, as they are downloaded from network, ideally once.
    echo "Cleaning up..."
    rm -rf initramfs initramfs.cpio.gz
}

#
#   MAIN
#   Heavy-lifting starts here!
#
# Ensure we are executing on the very same script directory.
cd ${CURR_DIR}

# Ensure we got all we need, otherwise make sure it is made available
ensure_cmd_availability qemu-system-x86_64  qemu-system-x86
ensure_cmd_availability wget                wget
ensure_cmd_availability cpio                cpio
ensure_cmd_availability gzip                gzip
ensure_cmd_availability sha256sum           coreutils

# Ensure we already downloaded needed binaries, otherwise download them
# In any case, the checksum is verified to make sure we are using the expected files
download_with_sha256 "${KERNEL_URL}"    "bzImage"   "${KERNEL_SHA256}"  "Linux kernel"
download_with_sha256 "${BUSYBOX_URL}"   "busybox"   "${BUSYBOX_SHA256}" "BusyBox"

# Create the initramfs!
echo "Creating initramfs..."
if [ -d initramfs ]; then
    echo "Removing existing initramfs directory..."
    rm -rf initramfs
fi
mkdir -p initramfs/{dev,proc,sys}
mkdir -p initramfs/{bin,sbin}

# Install the basics for our init script.
chmod +x busybox
cp busybox initramfs/bin/
ln -s busybox initramfs/bin/sh
ln -s busybox initramfs/bin/echo
ln -s busybox initramfs/bin/mount
ln -s busybox initramfs/bin/sleep

# Create "init" script that prints hello world and loops indefinitely.
cat > initramfs/sbin/init << 'EOF'
#!/bin/sh

# Mount necessary filesystems, so busybox does not complain about missing folders.
mount -t proc none /proc
mount -t sysfs none /sys
mount -t devtmpfs none /dev

# Print our Hello World forever, so we can see it through the console.
exec sh -c 'while true; do echo "Hello World"; sleep 1; done'
EOF
chmod +x initramfs/sbin/init

# Create initramfs.cpio.gz
cd initramfs
find . -print0 | cpio --null -ov --format=newc | gzip -9 > ../initramfs.cpio.gz
cd ${CURR_DIR}

# Finally, we can boot!
echo "Starting QEMU Linux system..."

# Run QEMU (serial console for hello world output, no graphics needed)
# "mon:stdio": Multiplex the serial so any CTRL+C is sent to the guest.
# Use Ctrl+A + X to exit.
qemu-system-x86_64 \
    -kernel bzImage \
    -initrd initramfs.cpio.gz \
    -m 256M \
    -nographic \
    -append "console=ttyS0 rdinit=/sbin/init" \
    -serial mon:stdio

# Bill always cleans up the directory, so it does not get messy after multiple runs.
# Be like Bill!
trap "cleanup" EXIT INT TERM
