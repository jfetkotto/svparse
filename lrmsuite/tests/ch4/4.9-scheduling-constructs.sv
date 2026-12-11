// lrm: 4.4.2.4 4.9.1 4.9.3 4.9.4 4.9.6 4.9.7
// expect: pass
module m (input logic clk);
  logic a, b, c;
  wire w;
  assign w = a;
  always @(posedge clk) begin
    a = b;
    b <= c;
    c <= #1 a;
  end
  initial begin
    force a = 0;
    release a;
    assign b = 1;
    deassign b;
  end
  function int f(); return 1; endfunction
  sub u (.p(a), .q(w));
endmodule
module sub (input p, output q); assign q = p; endmodule
