// lrm: 11.4.14.2
// expect: pass
module m;
  localparam logic [7:0] A = 8'b1100_0001;
  localparam logic [7:0] R = {<< {A}};
  localparam logic [7:0] N = {<< 4 {A}};
  localparam logic [7:0] B = {<< 8 {A}};
  localparam logic [7:0] S = {>> {A}};
  if (R !== 8'b1000_0011) $error("bit reverse %b", R);
  if (N !== 8'b0001_1100) $error("nibble swap %b", N);
  if (B !== A) $error("one byte slice");
  if (S !== A) $error("left to right keeps order");
endmodule
