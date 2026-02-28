# Canonical Technical Assessment


## Exercise 1 - Bootable Linux via QEMU

*In this exercise you are expected to create a shell script that will run in a Linux environment (Ubuntu 24.04 is recommended, but any other distro is valid as long as the choice is documented).*

*This shell script should create and run an AMD64 Linux system using QEMU that will print “hello world” after successful startup.*

*Bonus points for creating an image loadable through firmware rather than using QEMU Linux loading features (but not mandatory).*

*The system shouldn’t contain any user/session management or prompt for login information to access the filesystem.*

*You can use any version/flavor of the Linux kernel.*

*The script can either download and build the kernel from source on the host environment or download a publicly available pre-built kernel.*

*The script shouldn’t ask for any user input unless superuser privileges are necessary for some
functionality, therefore any additional information that you require for the script should be available in your repository.*

*The script should run within the working directory and not consume any other locations on the host filesystem*

### Proposed Solution
The solution involves generating an initramfs with the basic applets, so it can print the hello world.
The basic applets requires to mount the basic filesystems and provide echo (obviously).
A basic kernel is also needed so it can bootstrap our final script that will print the hello world.
Therefore, the script is composed as follows:

- Make sure we have all the necessary package in Ubuntu
- Download / verify if BusyBox / pre-compiled kernel is present locally
    - It will also perform a sanity-check if local file honors the expected checksum
- Create the initramfs
- Execute qemu

The script has been tested using a Docker container.


## Exercise 2 - Shred tool in Go

*Implement a Shred(path) function that will overwrite the given file (e.g. “randomfile”) 3 times with random data and delete the file afterwards.*

*Note that the file may contain any type of data.*

*You are expected to give information about the possible test cases for your Shred function, including the ones that you don’t implement - implementing the full test coverage is a bonus.*

*In a few lines briefly discuss the possible use cases for such a helper function as well as advantages and drawbacks of addressing them with this approach.*

### Proposed Solution
The exercise is clear, therefore i have moved straight into creating the go project and implementing the function.

I have done the following:
- Defined the errors using **errors** package, so i could improve the observability of my function. (in the tests, i could do *errors.Is* )
- Split the function in well-defined steps
    - Check if provided path exists
    - Check if provided path is a file (not anything else)
    - Check if filesize was greater than 0
        - If it does, then write 3 times randomic data for the whole size
        - The randomic data buffer was using chunks of 4096 to improve memory management
    - Finally, delete the file
- Skipping unnecessary steps
    - For instance, a file with size == 0, did not need to write randomic data, so this step was skipped

The 100% coverage was achieved through "Function Variable Swapping", that is swap calls to other packages.
During tests, these functions would be swapped to return whatever i needed for the test to complete.
This was possible thanks to the "defer" go call, so i can restore original function easily at the end of the test.

A [Makefile](exercise2/shred_go/Makefile) has been coded to simplify build, tests execution and test coverage report.

Also, a CLI has been added to actually allow to use the function on a shell.