// lrm: 30.4.4
// expect: pass
module m (input a, en, output y);
  specify
    if (en) (a => y) = 1;
    ifnone (a => y) = 2;
  endspecify
endmodule
