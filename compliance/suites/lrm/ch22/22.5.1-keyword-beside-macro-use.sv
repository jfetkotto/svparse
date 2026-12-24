// lrm: 22.5.1
// expect: pass
// A keyword is a token of its own, and so is the text of a macro use after it.
`define BEGIN begin
`define END end
`define REPORT(s) $display(s);
module top;
  int a;
  initial begin
    if (a == 1) a = 2;
    else`REPORT("other")
    if (a == 0) `BEGIN`END
  end
endmodule
