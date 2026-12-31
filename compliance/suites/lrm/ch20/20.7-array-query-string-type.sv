// lrm: 20.7 6.16
// expect: error
// kind: semantic
// error-line: 9
module m;
  typedef string txt;
  txt obj;
  initial $display("%d", $dimensions(obj));
  initial $display("%d", $dimensions(txt));
endmodule
