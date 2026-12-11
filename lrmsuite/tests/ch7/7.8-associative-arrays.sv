// lrm: 7.8 7.8.2 7.8.4
// expect: pass
module m;
  int by_int [int];
  string by_str [string];
  bit [7:0] by_byte [byte];
  int wild [*];
  logic [3:0] by_vec [logic [7:0]];
  typedef enum {A, B} e_t;
  int by_enum [e_t];
  initial begin
    by_int[5] = 1;
    by_str["x"] = "y";
    by_byte[8'hFF] = 1;
    wild[1] = 2;
    by_vec[8'h10] = 4'hF;
  end
endmodule
