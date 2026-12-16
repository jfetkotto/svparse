// lrm: 27.5
// expect: error
// kind: semantic
// error-line: 9
// A name after end shall equal the block's name, however that was written.
module m #(parameter int P = 1);
  if (P == 1) a: begin
    wire w;
  end : b
endmodule
