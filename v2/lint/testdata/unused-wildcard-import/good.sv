package p; typedef logic [3:0] nib_t; endpackage
package q; parameter int W = 4; endpackage
package r; int y; endpackage
import r::*;
module top;
  import p::*;
  import q::*;
  nib_t n;                             // a type through p
  logic [W-1:0] v;                     // a parameter through q
  function automatic int f(); return y; endfunction  // through $unit's r
endmodule
