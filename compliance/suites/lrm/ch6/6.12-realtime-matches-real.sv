// lrm: 6.12 6.23
// expect: pass
module top;
  if (type(real) != type(realtime)) $error("realtime is a synonym for real");
  if (type(shortreal) == type(realtime)) $error("shortreal is distinct");
endmodule
