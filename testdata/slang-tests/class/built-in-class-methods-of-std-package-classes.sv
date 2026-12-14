
class Pool extends semaphore;
    function new; super.new(1); endfunction
    function void pre_randomize; super.pre_randomize(); endfunction
    function void post_randomize; super.post_randomize(); endfunction
    function void reseed; super.srandom(3); endfunction
endclass

class Box extends mailbox #(int);
    function void post_randomize; super.post_randomize(); endfunction
endclass

class A;
endclass

class Ref extends weak_reference #(A);
    function new(A a); super.new(a); endfunction
    function void post_randomize; super.post_randomize(); endfunction
endclass

module m;
    semaphore s = new;
    mailbox #(int) mb = new;
    mailbox #(int) mb2;
    mailbox #(string) ms;
    A a = new;
    weak_reference #(A) w = new(a);
    process p;
    int i;
    string st;

    initial begin
        i = s.randomize();
        i = s.randomize() with { 1; };
        s.pre_randomize();
        s.post_randomize();
        s.srandom(1);
        s.set_randstate(s.get_randstate());
        s.rand_mode(0);
        s.constraint_mode(0);

        i = mb.randomize();
        mb.post_randomize();
        st = mb.get_randstate();

        i = w.randomize();
        w.srandom(2);

        p = process::self();
        i = p.randomize();
        p.post_randomize();
        p.srandom(1);
        p.set_randstate(p.get_randstate());
    end
endmodule
