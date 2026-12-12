// lrm: 22.14.9 22.14
// expect: pass
// 1800-2017 and 1800-2023 reserve the same keywords as 1800-2012.
`begin_keywords "1800-2017"
module a; logic l; interconnect ic; endmodule
`end_keywords
`begin_keywords "1800-2023"
module b; logic l; endmodule
`end_keywords
