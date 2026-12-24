// lrm: 23.3.2.3 23.3.3.4
// expect: error
// kind: semantic
// error-line: 9
// The name of an implicit .port_identifier connection shall be declared prior
// to the connection, and the instance s is not.
interface bus (bus s); endinterface
module top;
  bus s (.s);
endmodule
