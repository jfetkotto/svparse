
module top;
    class C;
        string s[][int];
        function f();
            s = {
                {0: "sv1", 1: "sv2"},
                {1: "sv2",  2: "sv4"}
            };
        endfunction
    endclass
endmodule
