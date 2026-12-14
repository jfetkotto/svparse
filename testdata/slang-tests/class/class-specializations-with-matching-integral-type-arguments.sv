
class box #(type T = int unsigned);
  typedef enum { empty, full } state_t;
endclass

module top;
  typedef bit [31:0] word_t;
  typedef logic [31:0] lword_t;
  box#(int unsigned)::state_t a;
  box#(word_t)::state_t b;
  box#(bit signed [31:0])::state_t c;
  box#(int)::state_t d;
  box#(lword_t)::state_t e;
  initial begin
    a = b;
    c = d;
    a = e;
  end
endmodule
