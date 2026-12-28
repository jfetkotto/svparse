// lrm: 10.4 23.8
// expect: error
// kind: semantic
// error-line: 10
module fifo; endmodule
module ram;
  fifo q();
endmodule
module drv;
  initial ram.q = 1;
endmodule
module soc;
  drv d();
endmodule
