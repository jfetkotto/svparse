
module m;
    int baz[];
    initial begin
        randsequence (main)
            main : first foo | rand join (baz) first first;
            first : if (baz) main := baz { $display("SDF"); } | repeat (baz) main;
            int bar(string first) : first;
            boz : bar bar("asdf") { $display(bar[0]); };
        endsequence

        randsequence()
            foo (string s) : { $display(s); };
        endsequence
    end
endmodule
