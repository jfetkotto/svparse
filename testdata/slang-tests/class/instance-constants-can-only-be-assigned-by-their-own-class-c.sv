
class A;
    const int ic;
    const int jc;
    const int kc;
    extern function new(bit b = 0);
endclass

function A::new(bit b = 0);
    ic = 1;
    this.jc = 2;
    if (b) begin kc = 3; end
endfunction

class P #(int N = 1);
    const int ic;
    function new(); ic = N; endfunction
endclass

class B extends A;
    const int bc;
    function new();
        super.new();
        bc = ic;
        ic = 5;
        super.jc = 6;
    endfunction
endclass

class C;
    const int ic;
    function new(C other, A a);
        ic = 1;
        other.ic = 2;
        a.kc = 3;
    endfunction
endclass

module top;
    P #(3) p;
    B b;
    C c;
endmodule
