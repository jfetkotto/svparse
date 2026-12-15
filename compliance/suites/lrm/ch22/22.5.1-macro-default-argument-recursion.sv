// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 8 13
// A macro whose default argument leads back to a use of the macro expands to
// itself, which is an error. The default is part of the macro's definition.
// Tools report it at the default (line 8) or at the use (line 13).
`define LOOP(x = `START) x
`define START `LOOP()
module m;
  localparam int A = 1;
  initial begin
    `START
  end
endmodule
