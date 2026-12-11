// lrm: 6.20.5 30.2
// expect: pass
module m (input a, output y);
  specparam tPD = 3;
  specparam tRISE = 1, tFALL = 2;
  specparam [7:0] w = 8'd5;
  specify
    (a => y) = (tRISE, tFALL, tPD);
  endspecify
  assign y = a;
endmodule
