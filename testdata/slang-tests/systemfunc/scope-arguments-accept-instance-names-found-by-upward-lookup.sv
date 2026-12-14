
`timescale 1ns/1ps
module k;
    initial begin
        int c;
        $printtimescale(k);
        $list(k);
        $scope(k);
        c = $timeunit(k);
        c = $timeprecision(k);
        $dumpports(k);
        c = $coverage_control(1, 1, 1, k);
    end
endmodule

module m;
    k k1();
    initial begin
        int c;
        $printtimescale(m);
        $list(m);
        $scope(m);
        c = $timeunit(m);
        c = $timeprecision(m);
        $dumpports(m);
        c = $coverage_control(1, 1, 1, m);
    end
endmodule

module leaf;
    initial begin
        int c;
        $printtimescale(b);
        $list(b);
        $scope(b);
        c = $timeunit(b);
        c = $timeprecision(b);
        $dumpports(b);
        c = $coverage_control(1, 1, 1, b);
    end
endmodule

module a;
    leaf l();
endmodule

module b;
endmodule
