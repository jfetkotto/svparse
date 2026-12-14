
module m;
  function automatic logic f(input logic [9:0] p0, input logic [1:0] p1);
    return p0[p1];
  endfunction

  localparam logic [7:0] p = f(10'd5, 2'b0z);
endmodule
