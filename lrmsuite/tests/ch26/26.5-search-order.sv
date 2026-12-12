// lrm: 26.5
// expect: pass
package p; int x = 1; endpackage
module m;
  import p::*;
  initial begin
    int x;
    x = 2;
  end
endmodule
