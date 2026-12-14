
class B;
    int a;
    function new(int a = 1);
        this.a = a;
    endfunction
endclass

class C extends B;
    int b;
    extern function new(int b, default);
endclass

function C::new(int b, default);
    this.b = b;
endfunction

module top;
    C c;
    initial c = new(2, 3);
endmodule
