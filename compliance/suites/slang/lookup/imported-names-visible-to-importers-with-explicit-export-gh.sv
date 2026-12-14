
package a_pkg;
   localparam A = 1;
endpackage

package b_pkg;
   import a_pkg::A;
   export a_pkg::A;
endpackage

package a2_pkg;
   localparam A = 2;
endpackage

module m;
  import b_pkg::*;
  import a2_pkg::*;
  localparam MW = A; // Ambiguous: b_pkg exports a_pkg::A and a2_pkg::A is imported.
endmodule
