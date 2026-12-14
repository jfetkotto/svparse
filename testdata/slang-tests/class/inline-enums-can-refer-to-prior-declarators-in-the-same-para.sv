
package p;
    localparam type T = int, U = enum { P1 = $bits(T) };
    parameter int a = 1, b = $bits(enum { P2 = a });
endpackage

localparam type T1 = int, U1 = enum { Q1 = $bits(T1) };

class c #(type T = int, U = enum { B = $bits(T) }, int a = 2, b = $bits(enum { D = a }),
          enum { E1, E2 } e = E2, f = E1);
    localparam type V = byte, W = enum { G = $bits(V) };
endclass

module m #(type T = int, U = enum { B = $bits(T) }, parameter enum { E1, E2 } e = E2, f = E1);
    parameter type V = byte, W = enum { G = $bits(V) };
    localparam int c = 7, d = $bits(enum { H = c });

    function automatic int func();
        localparam type X = int, Y = enum { F1 = $bits(X) };
        return F1;
    endfunction

    initial begin
        localparam type X = int, Y = enum { S1 = $bits(X) };
    end

    if (1) begin : g
        localparam type X = int, Y = enum { G1 = $bits(X) };
    end

    if (int'(B) != $bits(T)) $error("B");
    if (int'(G) != 8) $error("G");
    if (int'(H) != 7) $error("H");
    if (int'(e) != 1 || int'(f) != 0) $error("e and f");
endmodule

interface i;
    localparam type T = int, U = enum { I1 = $bits(T) };
endinterface

checker ck;
    localparam type T = int, U = enum { K1 = $bits(T) };
endchecker

module top;
    m m1();
    m #(.T(longint)) m2();
    i i1();
    ck ck1();

    if (int'(c#()::B) != 32) $error("c B");
    if (int'(c#(.T(longint))::B) != 64) $error("c B override");
    if (int'(c#(.a(3))::D) != 3) $error("c D");
    if (int'(c#()::G) != 8) $error("c G");
    if (int'(c#()::e) != 1 || int'(c#()::f) != 0) $error("c e and f");
endmodule
