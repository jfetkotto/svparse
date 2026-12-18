
module top;
    child ch();

    function automatic int f;
        return 12;
    endfunction

    task t;
    endtask
endmodule

module child;
    grandchild gc();

    initial $display(f());
endmodule

module grandchild;
    initial begin
        $display(f());
        t();
    end
endmodule
