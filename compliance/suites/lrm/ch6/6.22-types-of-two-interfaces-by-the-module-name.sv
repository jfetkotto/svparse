// lrm: 6.19.3, 6.22, 23.6
// expect: error
// kind: semantic
// error-line: 15
interface bus;
  typedef enum {A, B} state_t;
  state_t e;
endinterface
module m;
  bus i (), j ();
  if (1) begin : g
    initial begin
      m.i.e = i.e;
      i.e = m.i.e;
      m.i.e = j.e;
    end
  end
endmodule
