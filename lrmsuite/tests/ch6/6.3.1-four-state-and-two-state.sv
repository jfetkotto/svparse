// lrm: 6.3.1 6.11
// expect: pass
// A 4-state type holds 0, 1, x and z; a 2-state type turns x and z into 0.
module m;
  localparam logic [3:0] L = 4'b01xz;
  localparam bit [3:0] B = 4'b01xz;
  localparam int I = 32'hxxxx_xxxx;
  if (L !== 4'b01xz) $error("logic keeps x and z");
  if (B !== 4'b0100) $error("bit turns x and z into 0");
  if (I !== 0) $error("int is 2-state");
endmodule
