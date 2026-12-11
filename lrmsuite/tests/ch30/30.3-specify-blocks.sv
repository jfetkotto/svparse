// lrm: 30.3 30.4 30.4.2 30.4.5
// expect: pass
module m (input a, b, c, input [3:0] v, output y, z, output [3:0] w);
  specify
    (a => y) = 1;
    (a *> y, z) = 2;
    (a, b *> y) = 3;
    (v => w) = 4;
    (v *> w) = 5;
    (a +=> y) = 1;
    (a -=> y) = 1;
    (a +*> y) = 1;
    (a -*> y) = 1;
    (posedge a => (y : a)) = 1;
    (negedge a => (y +: a)) = 1;
    (posedge a *> (y : a)) = 1;
    (edge a => y) = 1;
    if (c) (a => y) = 1;
    if (!c) (a => y) = 2;
    ifnone (a => y) = 3;
    if (b == 1'b1) (posedge a => (y : a)) = 1;
    (a => y) = (1, 2);
    (a => y) = (1, 2, 3);
    (a => y) = (1, 2, 3, 4, 5, 6);
    (a => y) = (1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12);
    (a => y) = (1:2:3);
    (a => y) = (1:2:3, 4:5:6);
    specparam T = 5;
    specparam T1 = 1:2:3, T2 = 4;
    (b => z) = T;
    (b => z) = (T, T2);
  endspecify
  specify endspecify
endmodule
