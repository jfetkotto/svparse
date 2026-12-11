// lrm: 26.2 26.3
// expect: pass
package p;
  parameter int P = 1;
  localparam int L = 2;
  typedef enum { A, B } e_t;
  typedef struct { int x; } s_t;
  int v;
  function int f(int a); return a; endfunction
  task t; endtask
  class C; endclass
  let l = 1;
  sequence s; v; endsequence
  property pr; v; endproperty
  covergroup cg; endgroup
  const int K = 3;
  import q::*;
endpackage : p
package q; int w; endpackage
module top;
  int n;
  p::s_t s;
  initial begin
    n = p::P;
    n = p::A;
    n = p::f(1);
    p::t();
    p::v = 1;
  end
endmodule
