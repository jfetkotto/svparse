
package a_pkg;
   localparam A = 1;
endpackage

package b_pkg;
   import a_pkg::A;
endpackage

module m;
  localparam MW = b_pkg::A; // Error: A is imported but not exported from b_pkg.
endmodule
