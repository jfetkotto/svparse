// lrm: 26.3
// expect: pass
// Only what is declared or imported before a reference is searched for it:
// the import of p::* below the uses supplies neither a_t nor v, so both are
// the compilation unit's.
typedef shortint a_t;
parameter int v = 7;
package p;
  typedef int a_t;
  parameter int v = 5;
endpackage
module m;
  localparam int W = $bits(a_t);
  localparam int V = v;
  import p::*;
  if (W != 16) $error("W");
  if (V != 7) $error("V");
  if ($bits(a_t) != 32) $error("a_t");
endmodule
