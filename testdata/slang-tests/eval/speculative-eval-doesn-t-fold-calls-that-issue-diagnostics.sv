
module m(output logic [7:0] q, output logic r, output logic [1:0] r2, output logic [7:0] s,
         output logic [7:0] t, output logic [7:0] u, output logic [7:0] w);
  function automatic logic f(input logic [9:0] p0, input logic [1:0] p1);
    return p0[p1];
  endfunction

  function automatic logic wrapped(input logic [1:0] p1);
    return f(10'd5, p1);
  endfunction

  logic [15:0] pattern = 16'hB278;
  always @(*) begin
    q = f(10'd5, 2'b0z);
    r = pattern[f(10'd5, 2'b0z)];
    r2 = pattern[wrapped(2'bx1) +: 2];
    s = 8'd1 << f(10'd5, 2'b0z);
    t = f(10'd5, 2'b0z) ? 8'd1 : 8'd2;
    u = f(10'd5, 2'd1);
  end
  assign w = f(10'd5, 2'b0z);
endmodule
