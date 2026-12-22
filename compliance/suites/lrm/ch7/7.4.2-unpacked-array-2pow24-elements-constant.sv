// lrm: 7.4.2 10.9.1
// expect: pass
// A constant array of 16777216 (2^24) elements, which an implementation shall
// allow (LRM 7.4.2), takes its value from an assignment pattern with a
// default, a replication or index keys (LRM 10.9.1), and its elements are
// read back at elaboration.
module m (input logic [23:0] a, output logic [7:0] q, output int r);
  localparam logic [7:0] F [16777216] = '{default: 8'h5};
  localparam logic [7:0] R [16777216] = '{8388608{8'h1, 8'h2}};
  localparam int K [4096][4096] = '{5: '{default: 9}, 4095: '{7: 8, default: 2}, default: 1};
  assign q = F[a] + R[a];
  assign r = K[a[23:12]][a[11:0]];
  if (F[0] != 8'h5 || F[16777215] != 8'h5) $error("default");
  if (R[0] != 8'h1 || R[1] != 8'h2 || R[16777215] != 8'h2) $error("replication");
  if (K[5][4095] != 9 || K[4095][7] != 8 || K[4095][6] != 2 || K[4][7] != 1) $error("keys");
endmodule
