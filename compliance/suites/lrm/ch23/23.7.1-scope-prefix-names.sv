// lrm: 23.7.1
// expect: pass
package p;
  typedef struct { int a; } s_t;
  int v;
  localparam int K = 3;
  function int f(); return 1; endfunction
endpackage
module top;
  p::s_t s;
  int n;
  initial begin
    n = p::v;
    n = p::K;
    n = p::f();
    n = s.a;
  end
endmodule
