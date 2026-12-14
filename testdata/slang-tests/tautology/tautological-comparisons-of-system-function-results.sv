
class C;
    rand int x;
endclass

module m;
    int arr[string];
    string k;
    logic [7:0] x;
    int i;
    C obj;
    logic c;

    always_comb begin
        c = $test$plusargs("foo") == 2;
        c = arr.exists("a") > 1;
        c = arr.first(k) < 2;
        c = obj.randomize() == 5;
        c = $unsigned(x[3:0]) < 16;

        // None of these warn.
        c = arr.first(k) == -1;
        c = $test$plusargs("foo") == 1;
        c = $countones(x) < 8;
        c = $signed(x[3:0]) < 7;
    end
endmodule
