// lrm: 18.5.7 18.5.7.1 18.5.7.2
// expect: pass
module m;
  class C;
    rand int a [4];
    rand int m2 [3][3];
    rand int q [$];
    rand int d [];
    constraint f1 { foreach (a[i]) a[i] inside {[0:10]}; }
    constraint f2 { foreach (a[i]) if (i > 0) a[i] > a[i-1]; }
    constraint f3 { foreach (m2[i, j]) m2[i][j] == i + j; }
    constraint f4 { foreach (q[i]) q[i] != 0; }
    constraint f5 { foreach (d[i]) { d[i] > 0; d[i] < 100; } }
    constraint f6 { a.sum() with (item) == 20; }
    constraint f7 { q.size() < 10; d.size() == 4; }
    constraint f8 { a.sum() with (int'(item)) < 100; }
    constraint f9 { a.product() with (item) != 0; }
    constraint f10 { a.and() with (item) != 0; a.or() with (item) != 0; a.xor() with (item) != 0; }
  endclass
endmodule
