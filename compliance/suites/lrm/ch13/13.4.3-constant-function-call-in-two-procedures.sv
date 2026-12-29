// lrm: 13.4.3 9.2.2.2 6.20.4
// expect: pass
// Each call is where a constant is required, so it is evaluated at elaboration
// time and not by the procedure: neither always_comb assigns the result of f.
package p;
  function int f(int a);
    f = a + 1;
  endfunction
endpackage
module top #(int N = 2) (input logic [7:0] a, output logic [7:0] b, c);
  always_comb begin
    logic [p::f(N):0] t;
    t = a[3:0];
    b = t;
  end
  always_comb begin
    localparam int L = p::f(N);
    c = 8'(L) + p::f(N)'(a);
  end
endmodule
