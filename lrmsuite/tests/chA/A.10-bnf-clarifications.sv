// lrm: A.10
// expect: pass
// The A.10 footnotes constrain what the grammar accepts.
module m;
  parameter int P = 1;
  localparam int L = P + 1;
  genvar g;
  initial begin
    automatic int a = 1;
    static int b = 2;
  end
endmodule
