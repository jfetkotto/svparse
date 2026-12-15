
(* a1 = $bits(enum { A1 = 1 }) *) package p;
endpackage

(* a2 = $bits(enum { A2 = 1 }) *) interface I;
    typedef enum logic [1:0] { E0, E1 } e_t;
    logic [3:0] b, c;
    modport mp(output .R(b[E1:0]), output .S(c[$bits(enum logic [1:1] { M1 }) + int'(M1):0]));
endinterface

module m({a[1:0], a[3:$bits(enum logic [2:1] { N1 }) + int'(N1)]}, .x(d[$bits(enum logic [1:1] { N2 }) + int'(N2):0]));
    input [3:0] a;
    input [3:0] d;

    (* a3 = $bits(enum { A3 = 1 }) *) function void f; endfunction
    (* a4 = $bits(enum { A4 = 1 }) *) if (1) begin : g end
    (* a5 = $bits(enum { A5 = 1 }) *) covergroup cg; endgroup
endmodule

class C;
    logic [4:0] x;
    (* a6 = $bits(enum { A6 = 1 }) *) constraint c { 1; }
    function int f();
        return $bits(enum { T1 = $bits(this.x) }) + int'(T1);
    endfunction
endclass
