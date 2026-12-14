
class A;
    constraint c { 1; }
    function void foo;
        c.constraint_mode(1);
    endfunction

    rand int i;
    struct { rand int i; } asdf[3];
endclass

class B;
    virtual function int randomize(); endfunction
    function int pre_randomize(); endfunction
    extern function void post_randomize(int i);
endclass

function void B::post_randomize(int i); endfunction

module m;
    A a = new;
    int i;
    string s;
    initial begin
        i = a.randomize();
        a.pre_randomize();
        a.post_randomize();
        s = a.get_randstate();
        a.set_randstate(s);
        a.srandom(1);
        a.rand_mode(1);
        a.constraint_mode(0);
        i = a.c.constraint_mode();
        a.asdf[0].i.rand_mode(1);

        // Errors
        i = a.constraint_mode(1);
        a.c.constraint_mode();
        i = a.c.constraint_mode(1);
    end
endmodule
