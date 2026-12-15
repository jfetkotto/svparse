
class C;
    rand int i;
    function void f();
        rand_mode(0);
        this.rand_mode(0);
        i.rand_mode(0);
    endfunction
endclass
module top;
    C c;
    function void make();
        c = new();
        c.rand_mode(0);
    endfunction
    initial begin
        make();
    end
endmodule
