
module m;
    initial begin
        string s;
        $stacktrace;
        s = $stacktrace;
    end

    function automatic void f;
        $stacktrace;
        void'($stacktrace);
    endfunction
endmodule
