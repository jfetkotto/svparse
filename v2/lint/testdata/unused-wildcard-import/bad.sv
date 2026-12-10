package p; int x; endpackage
package q; int y; endpackage
module top;
  import p::*;
  import q::*;                         // want
  int z = x;
endmodule
