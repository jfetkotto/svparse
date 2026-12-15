
module m;
    function void f(); endfunction
    task t; endtask

    int a, q[$];
    string s;
    logic clk;
    initial begin
        s = $typename(f());
        $cast(a, f());
        a = $isunbounded(q.delete());
        $finish(f());
        a = $stable(f(), @(posedge clk));
        $display(t());
        case (f()) default: ; endcase
        a = f() inside {1};

        // These are fine.
        f();
        void'(q.pop_back());
        $display(a,,a);
        case (a) default: ; endcase
    end
endmodule
