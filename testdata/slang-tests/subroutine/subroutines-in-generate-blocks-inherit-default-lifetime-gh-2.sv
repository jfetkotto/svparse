
module automatic m;
    if (1) begin : g1
        function int f; int n = 0; return n; endfunction
        if (1) begin : g2
            task t; endtask
        end
    end
    for (genvar i = 0; i < 2; i++) begin : g3
        function int f; int n = 0; return n; endfunction
    end
    case (1)
        1: begin : g4
            function int f; int n = 0; return n; endfunction
        end
    endcase
endmodule

interface automatic i;
    if (1) begin : g
        function int f; int n = 0; return n; endfunction
    end
endinterface

program automatic p;
    if (1) begin : g
        function int f; int n = 0; return n; endfunction
    end
endprogram

module s;
    if (1) begin : g
        function int f; return 0; endfunction
    end
    i i1();
    p p1();
endmodule
