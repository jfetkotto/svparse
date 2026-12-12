// lrm: 19.5.7
// expect: pass
module m;
  logic [3:0] v;
  covergroup cg;
    coverpoint v {
      bins low = {[0:7]};
      bins high = {[8:15]};
    }
  endgroup
endmodule
