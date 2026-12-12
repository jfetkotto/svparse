// lrm: 3.9
// expect: pass
// A package shares declarations, reached by import or by the :: scope operator.
package p;
  localparam int W = 8;
  typedef logic [W-1:0] word_t;
endpackage
module m;
  import p::word_t;
  word_t w;
  if ($bits(w) != p::W) $error("package type width");
endmodule
