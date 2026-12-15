
class A;
    int i;
endclass

class C;
    task t1(A a);
        if (a.i != 3)
            a.i = 3;
    endtask

    task t2(A a);
        A a1 = a;
        a1.i = 3;
    endtask
endclass

module m;
    A a = new;
    C c = new;
    initial begin
        c.t1(a);
        c.t2(a);
    end
endmodule
