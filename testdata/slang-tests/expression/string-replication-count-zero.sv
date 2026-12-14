
module m;
    string s = "ab";
    string q[$];
    bit [7:0] w;
    string r;
    initial begin
        q = {"a", {0{s}}};
        w = {8'h41, {0{"ab"}}};
        r = {{0{"ab"}}};
        r = {8'h41, {0{s}}};
    end
endmodule
