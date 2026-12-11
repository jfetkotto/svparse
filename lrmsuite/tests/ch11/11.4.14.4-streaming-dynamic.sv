// lrm: 11.4.14.4
// expect: pass
module m;
  byte q [$];
  byte d [];
  int i;
  initial begin
    i = {>> {q}};
    {>> {d}} = i;
    q = {<< byte {d}};
  end
endmodule
