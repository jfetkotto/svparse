
class C;
    function void f1(ref bit [3:0] a);
        a = 4'hF;
    endfunction

    function int unsigned f2();
        bit [3:0] a;
        f1(a);
        return 0;
    endfunction
endclass

module top;
    C c = new;
    initial void'(c.f2());
endmodule
