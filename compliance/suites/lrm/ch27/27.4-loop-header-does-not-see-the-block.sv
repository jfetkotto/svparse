// lrm: 27.4 23.9
// expect: pass
// The generate block of a loop "comprises a separate scope", so the header does
// not see what the block declares, only the genvar and what is around the loop.
module m;
  localparam int LO = 1, N = 3, S = 1;
  int count [8];
  for (genvar i = LO; i < N; i += S) begin : g
    localparam int LO = 5;
    localparam int N = 7;
    int S;
    localparam int I = i;
    if (I < 1 || I > 2) $error("the block of %0d", I);
    if (N != 7 || LO != 5) $error("the names of the block");
    assign count[i] = LO + N + S;
  end
endmodule
