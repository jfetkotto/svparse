// lrm: 5.11 10.9.1
// expect: pass
// An array literal lists the elements, repeats them, names indices or gives
// a default.
module m;
  localparam int A [3] = '{1, 2, 3};
  localparam int B [4] = '{2{5, 6}};
  localparam int C [4] = '{default: 7};
  localparam int D [4] = '{0: 1, 2: 3, default: 0};
  localparam int E [2][2] = '{'{1, 2}, '{3, 4}};
  if (A[2] != 3) $error("list");
  if (B[3] != 6) $error("replication");
  if (C[1] != 7) $error("default");
  if (D[2] != 3 || D[1] != 0) $error("index keys");
  if (E[1][0] != 3) $error("nested");
endmodule
