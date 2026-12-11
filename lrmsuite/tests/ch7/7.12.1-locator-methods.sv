// lrm: 7.12.1
// expect: pass
module m;
  int a [] = '{1, 2, 3, 4};
  int q [$];
  int idx [$];
  initial begin
    q = a.find with (item > 2);
    q = a.find_first with (item > 2);
    q = a.find_last with (item > 2);
    idx = a.find_index with (item == 3);
    idx = a.find_first_index with (item < 3);
    idx = a.find_last_index with (item < 3);
    q = a.min();
    q = a.max();
    q = a.unique();
    idx = a.unique_index();
    q = a.unique with (item % 2);
  end
endmodule
