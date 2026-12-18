
package p;
    function automatic void f();
        process proc = process::self();
        semaphore s = new;
        mailbox #(int) m = new;
    endfunction
endpackage
