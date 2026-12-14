// lrm: 19.5.3
// expect: pass
module m;
  logic [3:0] v;
  covergroup cg;
    cp1: coverpoint v;
    cp2: coverpoint v { option.auto_bin_max = 4; }
  endgroup
  cg c = new;
endmodule
