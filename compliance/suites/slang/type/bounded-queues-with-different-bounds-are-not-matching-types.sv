
class box #(type T = int);
    typedef enum { empty, full } state_t;
endclass

class base;
    typedef int q5_t[$:5];
    virtual function void f(q5_t x); endfunction
endclass

class derived extends base;
    typedef int q10_t[$:10];
    virtual function void f(q10_t x); endfunction
endclass

class c;
    typedef int q5_t[$:5];
    typedef int q10_t[$:10];
    extern function void f(q5_t x);
endclass

function void c::f(q10_t x);
endfunction

module m #(parameter type T = int);
endmodule

module top;
    typedef int q5_t[$:5];
    typedef int q5b_t[$:5];
    typedef int q10_t[$:10];
    typedef int qu_t[$];

    localparam bit a = type(q5_t) == type(q10_t);
    localparam bit b = type(q5_t) == type(qu_t);
    localparam bit c = type(q5_t) == type(q5b_t);

    box#(q5_t)::state_t s1;
    box#(q5b_t)::state_t s2;
    initial s1 = s2;

    q5_t x;
    q10_t y;
    qu_t z;
    initial begin
        x = y;
        x = z;
    end

    m #(q5_t) m1();
    m #(q10_t) m2();
endmodule
