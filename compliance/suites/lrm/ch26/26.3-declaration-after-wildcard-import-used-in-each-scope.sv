// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 14, 20, 28, 35, 41, 47
// A reference that a wildcard import satisfies makes the name locally visible in
// the scope of the import, whichever that is, and a later declaration of it
// there is illegal.
package p;
  int v;
  parameter int N = 3;
  localparam int L = 4;
  typedef int T;
endpackage
import p::*;  int y = v;  int v;

module blocks;
  if (1) begin : g
    import p::*;
    logic [N:0] a;
    parameter int N = 2;
  end
endmodule
module loops;
  for (genvar i = 0; i < 2; i++) begin : g
    import p::*;
    T a;
    // The next line is wrong once, though the loop makes two of it.
    typedef byte T;
  end
endmodule
module subroutines;
  function automatic void f();
    import p::*;
    logic [L:0] a;
    localparam int L = 2;
  endfunction
endmodule
module header import p::*; ();
  class K;
    logic [N:0] a;
  endclass  localparam int N = 2;
endmodule
module procedures;
  initial begin
    import p::*;
    int a = v;
    int v;
  end
endmodule
