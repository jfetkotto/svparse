// lrm: 11.4.12.1 6.16
// expect: error
// kind: semantic
// error-line: 11 12 13 14
// A multiplier of zero gives the empty string if each operand is a string
// literal or of type string (Table 6-9). With another, and none of type string
// (11.4.12.2), it is a replication of bits, which cannot stand alone.
module m;
  string s;
  byte b;
  localparam string A = {0{8'h41, "b"}};
  initial s = {0{b, "b"}};
  bit [7:0] v = {0{8'h41, "b"}};
  initial $display({0{"b", 8'h41}});
endmodule
