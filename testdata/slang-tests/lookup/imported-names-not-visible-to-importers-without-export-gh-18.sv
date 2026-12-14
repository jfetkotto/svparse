
package a_pkg;
   localparam A = 1;
endpackage

package b_pkg;
   import a_pkg::A;
endpackage

package a2_pkg;
   localparam A = 2;
endpackage

module m;
  import b_pkg::*;
  import a2_pkg::*;
  localparam MW = A; // a_pkg::A is not exported from b_pkg, so this is a2_pkg::A.
endmodule
