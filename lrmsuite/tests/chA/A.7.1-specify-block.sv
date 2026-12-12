// lrm: A.7.1
// expect: pass
// A specify block holds specparams, paths, timing checks and pulse style
// controls.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    specparam t = 1;
    (a => y) = t;
    $setup(a, posedge clk, 1);
    pulsestyle_onevent y;
    pulsestyle_ondetect y;
    showcancelled y;
    noshowcancelled y;
  endspecify
endmodule
