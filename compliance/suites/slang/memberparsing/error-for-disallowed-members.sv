
interface I;
    module m; endmodule
    if (1) begin
        and (1, 2);
    end
endinterface

assign foo = 3;

module m;
    if (1) begin input i; end
    modport m(input a);
endmodule

program p;
    always begin end

    clocking f @bar;
        int i = 4;
    endclocking
endprogram

package p;
    assign foo = 3;
endpackage
