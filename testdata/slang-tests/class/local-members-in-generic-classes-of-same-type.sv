
class A #(type T = int);
    typedef A#(T) this_type;
    local T bar;

    function void foo;
        this_type tt;
        tt.bar = 1;
    endfunction
endclass

module m;
    A#(int) a1;
    A#(real) a2;
    initial begin
        a1.foo();
        a2.foo();
    end
endmodule
