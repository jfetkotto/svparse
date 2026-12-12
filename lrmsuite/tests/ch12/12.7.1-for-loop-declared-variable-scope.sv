// lrm: 12.7.1
// expect: error
// kind: semantic
// error-line: 9
module m;
  int n;
  initial begin
    for (int k = 0; k < 3; k++) n++;
    n = k;
  end
endmodule
