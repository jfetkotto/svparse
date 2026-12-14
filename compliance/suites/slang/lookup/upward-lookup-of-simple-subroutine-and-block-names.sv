
module c;
    int z;
    initial begin
        pt;
        vf;
        disable blk;
        disable pt;
        z = v;
    end
endmodule

module b;
    int v;
    initial begin : blk
        #10;
    end
    task pt; endtask
    function void vf; endfunction
    c c1();
endmodule

module top;
    b b1();
endmodule
