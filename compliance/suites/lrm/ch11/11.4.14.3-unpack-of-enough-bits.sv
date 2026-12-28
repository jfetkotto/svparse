// lrm: 11.4.14.3
// expect: pass
module s #(parameter int N = 1) ();
  int a, b, c;
  logic [N-1:0] v;
  int u [3];
  initial begin
    {>>{a, b, c}} = 96'b1;
    {>>{a, b, c}} = 100'b11111;
    {>>{a, b, c}} = v;
    {<<{u}} = v;
    if (N < 96) {>>{a, b, c}} = a;
  end
endmodule
module m;
  s #(96) x ();
endmodule
