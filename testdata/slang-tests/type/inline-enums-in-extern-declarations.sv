
extern module m #(parameter int i = 1)(input logic a, enum { A = $bits(a) } b);

class C;
    extern function int f(logic a, enum { B = $bits(a) } b);
endclass

function int C::f(logic a, enum { B = $bits(a) } b);
    return 0;
endfunction

module top;
    import "DPI-C" function void g(int a, int b = $bits(enum { D = $bits(a) }));
endmodule
