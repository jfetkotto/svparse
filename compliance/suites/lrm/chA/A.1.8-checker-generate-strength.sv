// lrm: A.1.8 A.2.2.2 10.3.4
// expect: error
// kind: syntax
// error-line: 8
module m(input wire i, output wire y);
  checker ck;
    if (1) begin
      assign (weak0,weak0) y=i;
    end
  endchecker
  ck c();
endmodule
