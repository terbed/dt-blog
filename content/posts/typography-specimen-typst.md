---
title: Typography specimen, maths in Typst
date: 2026-12-24
tags: [meta]
summary: The mathematics of the typography specimen, written in Typst instead of LaTeX, to compare the two.
draft: true
math: typst
---

## Mathematics

Inline formulas have to behave like words: $e^(i pi) + 1 = 0$ should not push the lines apart, and neither should $sum_(k=0)^n r^k$, although it will try. Display formulas get the room they ask for. A type scale is a geometric sequence, so the sizes on a page can be written down rather than felt:

$$
f_n &= f_0 thin r^n \
f_(n+1) / f_n &= r quad "for every" n in ZZ
#tag("1")
$$

where $f_0$ is the body size and $r$ the ratio between neighbours. A slanted roman, the thing you get when a font has no italic, is a matrix too:

$$
vec(x', y') = mat(1, solid(tan theta); 0, 1) vec(x, y) #tag("2")
$$

Only the underlined term does any work. A true italic is a different drawing altogether, and Eq. (2) is what it looks like when nobody drew it.

## A derivation

From the post on the [moving average](/writing/exponentially-weighted-moving-average/), where $alpha in (0, 1)$ is the smoothing factor and $marked(y_0)$ the initial condition. Unrolling the recursion a few times gives

$$
solid(y_1) &= alpha x_1 + (1 - alpha) marked(y_0) \
dashed(y_2) &= alpha x_2 + (1 - alpha) solid(y_1) = alpha x_2 + alpha (1 - alpha) x_1 + (1 - alpha)^2 marked(y_0)
$$

and from this the general formula:

$$
y_t &= (1 - alpha)^t marked(y_0) + alpha sum_(k=1)^t (1 - alpha)^(t-k) x_k \
&= alpha sum_(k=0)^(t-1) (1 - alpha)^k x_(t-k) + (1 - alpha)^t marked(y_0)
#tag("1.3")
$$

The weights add up to one, because the sum is geometric:

$$
S &= (1 - alpha)^t + sum_(k=0)^(t-1) alpha (1 - alpha)^k \
&= (1 - alpha)^t + (alpha [1 - (1 - alpha)^t]) / (1 - (1 - alpha)) \
&= (1 - alpha)^t + 1 - (1 - alpha)^t \
&= 1.
#tag("1.7")
$$

For large $t$ the first term loses its significance, as $lim_(t -> oo) (1 - alpha)^t -> 0$.
