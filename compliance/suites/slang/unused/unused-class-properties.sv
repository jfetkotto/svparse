
class C;
    int i;
    int j;
    int k;
    local int l;
    local int m;
    local int n;

    (*unused*) function void foo;
        j = k;
        m = n;
    endfunction
endclass

class D;
    rand int unsigned cnt;

    constraint my_cons_c {
        cnt inside {[100:200]};
    }

    task body();
        repeat (cnt) begin
            // test traffic
        end
    endtask

endclass

class E;
    (*unused*) task body();
        D d = new();
        void'(d.randomize());
        d.body();
    endtask

    function void pre_randomize();
    endfunction

    function void post_randomize();
    endfunction
endclass

class C1;
    int a;

    (*unused*) function void f();
        if (a == 3) begin
        end
    endfunction
endclass

class C2;
    C1 c1;
endclass

module top;
    C1 c1;
    C2 c2;
    initial begin
        c1 = new();
        c2 = new();
        c2.c1 = c1;
        c2.c1.a = 3;
    end
endmodule
