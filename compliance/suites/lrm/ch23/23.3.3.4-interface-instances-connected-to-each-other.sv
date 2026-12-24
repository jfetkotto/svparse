// lrm: 23.3.3.4 6.10
// expect: error
// kind: semantic
// error-line: 10
// "b" is not declared previously where a is connected, so it is no interface
// instance there. The connection of b to a is legal.
interface bus (bus p); endinterface
module top;
  // a and b would each be the other's port.
  bus a (b);
  bus b (a);
endmodule
