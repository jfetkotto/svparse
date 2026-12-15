
interface I;
    int i;
    modport mod (input i);
endinterface

module m(input int x = 3);
endmodule

module n({a, b}, c, d);
    input a,b,c;
    I d;
endmodule

module o(I i);
endmodule

module p({a, b});
    input a, b;
endmodule

module q(input r);
endmodule

module s(I y);
endmodule

module t(I z);
endmodule

module u(I z[3]);
endmodule

module v(input int qq);
endmodule

module w(t t);
endmodule

module asdf(a[2:1]);
    input logic [3:0] a;
endmodule

module top;
    I i();
    logic r;

    m m1();
    m m2(2, 3);
    m m3((* foo = 1 *));
    m m4((* foo = 2 *) .x);
    m m5((* foo = 3 *) .*);
    n n1(.c(0));
    o o1(.i(), .foo(2));
    o o2((* baz = 3 *) .i);
    o o3((* baz = 3 *) .i(i));
    p p1((* bar = 2 *));
    q q1((* baz = 4 *) .r);
    s s1(.y);
    t t1(.z);

    I z();
    I arr[foo]();

    u u1(.z(z.mod));
    u u2(.z(arr));

    logic signed [1:0] qq;
    v v1(.qq);

    w w1(t);

    asdf aa1(.a(3));
endmodule
