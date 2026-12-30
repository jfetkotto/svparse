// lrm: 6.5 9.6.2
// expect: error
// kind: semantic
// error-line: 16
// The block does not end by itself, but once another process disables it execution
// resumes at the statement following it, which assigns v procedurally.
module m (input logic clk, stop);
  int v, n;
  initial begin
    begin : b
      forever @(posedge clk) n++;
    end
    v = 1;
  end
  always @(posedge stop) disable b;
  assign v = n;
endmodule
