// lrm: 11.12
// expect: error
// kind: syntax
// error-line: 9
module m;
  logic [7:0] a, r;
  initial begin
    // The let declaration needs "= expression".
    let inc(x) x + 1;
    r = a;
  end
endmodule
