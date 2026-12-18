
class A;
    rand int x;
    rand int arr[4];
    rand bit [7:0] pv;
    rand struct { rand int a; } s;
    constraint c { x > 0; }
endclass

module m;
    A a;
    int r;
    initial begin
        void'(a.x.rand_mode());
        void'(a.c.constraint_mode());
        r = a.arr[1].rand_mode();
        r = a.s.a.rand_mode();
        if (r != 0) a.x.rand_mode(1);
        a.arr.rand_mode(0);
        a.s.rand_mode(0);

        r = a.arr.rand_mode();
        r = a.s.rand_mode();
        r = a.x.rand_mode(1);
        a.pv[1].rand_mode(0);
        a.pv[3:0].rand_mode(0);
        r = a.pv[1].rand_mode();
    end
endmodule
