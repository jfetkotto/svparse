
module m;
    function [3:0] f1(input [3:0] value);
        f1 = value;
    endfunction

    function automatic [3:0] f2(input [3:0] value);
        f2 = value;
    endfunction
endmodule

class C;
    function int f3;
        return 1;
    endfunction
endclass
