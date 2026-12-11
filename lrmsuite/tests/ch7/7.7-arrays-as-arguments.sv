// lrm: 7.7
// expect: pass
module m;
  function int sum(int a [4]);
    sum = 0;
    foreach (a[i]) sum += a[i];
  endfunction
  function int count(int a []);
    count = a.size();
  endfunction
  task fill(output int a [4]);
    a = '{1, 2, 3, 4};
  endtask
  int x [4];
  int y [];
  int n;
  initial begin
    fill(x);
    n = sum(x);
    n = count(x);
    n = count(y);
  end
endmodule
