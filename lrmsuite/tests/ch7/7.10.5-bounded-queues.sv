// lrm: 7.10.5
// expect: pass
module m;
  int q [$:3];
  initial begin
    q = '{1, 2, 3, 4};
    q.push_back(5);
  end
endmodule
