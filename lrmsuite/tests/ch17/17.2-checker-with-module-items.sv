// lrm: 17.2
// expect: error
// kind: semantic
// A checker has no nets, ports of its own kind, or module instantiations.
checker c;
  wire w;
endchecker
