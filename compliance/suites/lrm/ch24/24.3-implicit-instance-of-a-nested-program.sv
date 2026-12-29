// lrm: 24.3 20.10.1
// expect: error
// kind: semantic
// error-line: 8
// A nested program with no ports that nothing instantiates has one instance.
interface bus;
  program check;
    if (1) $error("instantiated once");
  endprogram
endinterface
module top;
  bus b ();
endmodule
