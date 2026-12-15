
package p;
    checker c; endchecker
endpackage

checker c1; p::c foo(); endchecker

module m;
    $unit::c1 bar();
endmodule
