// lrm: 13.4.3
// expect: pass
module m;
  function automatic int clog2(int v);
    int r = 0;
    v = v - 1;
    while (v > 0) begin r++; v = v >> 1; end
    return r;
  endfunction
  localparam int W = clog2(33);
  logic [W-1:0] bus;
  if (W != 6) $error("clog2 = %0d", W);
  if ($bits(bus) != 6) $error("bits");
endmodule
