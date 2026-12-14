
module top;
    int x;
endmodule

module m;
    function automatic void test;
        // Hierarchical reference not allowed - not in current scope
        void'(std::randomize($root.top.x));
    endfunction
endmodule
