---
title: Typography specimen
date: 2026-12-24
tags: [meta]
summary: A page that uses every typographic device this site owns, once, so that whatever breaks will break here first.
draft: true
---

Type foundries sell their work with specimens: single sheets on which a typeface shows its whole range, usually by way of a sentence about a fox. This is the same thing for a website. Every device the site knows how to set appears below at least once, and I have tried to give each of them something to say, because a paragraph of filler tells you what the letters look like and nothing about whether you would want to read them. If something on this page looks wrong, it is wrong everywhere; if it looks right, you may close the tab and never think about it again, which is the highest compliment typography ever gets.

## The measure

The first decision is the length of the line. Too long, and the eye loses its place on the way back to the left margin; too short, and it never gets up to speed. Somewhere around **sixty-six characters** is the traditional answer, and the traditional answer is *annoyingly* good. In CSS it costs one declaration, `max-width: 66ch`, and a small argument about what a `ch` is.[^ch] The rest of the page is a consequence: leading follows from the measure, and margins get whatever is left over.[^margins]

[^ch]: One `ch` is the advance width of the digit `0` in the current font, not of an average letter. Digits are wider than most lowercase text, so a box of $n$ such units holds roughly $1.1n$ to $1.2n$ real characters. Ask for sixty-six, and you are served about seventy-five.

[^margins]: What is left over is not waste. A margin is where a reader rests a thumb on paper and a thought on screen, and it is the only part of the page that can hold a remark without interrupting anyone. Footnotes send you to the basement and make you find your own way back. Parentheses (like this one) stand in the doorway. A note beside the text simply waits until you look up, which is all most asides deserve. This one is deliberately long, to see what the margin does when somebody will not stop talking.

### Emphasis, in order of volume

A text has several ways of raising its voice, and it should use the quietest one that works:

1. *Italics*, for the word you would lean on when speaking.
2. **Bold**, for the word a skimming reader must not miss.
3. ***Both***, for people who also underline.

The same list, unordered, would claim that the choices are equal. They are not. These are:

- Links, which should look like links
  - [inside the site](/writing/exponentially-weighted-moving-average/), where I am responsible for them
  - [outside it](https://pandoc.org/), where I am not
  - and [further up this page](#the-measure), where neither of us has to go far
- Struck text, for ~~mistakes~~ revisions
- Bare addresses, such as https://terbe.dev, which are honest if not pretty

#### A fourth-level heading

If you need one of these, the section above it is probably two sections. It exists because appendices exist.

### Things still to be done

- [x] Choose a typeface
- [x] Choose it again
- [ ] Stop choosing typefaces

## Other people's words

Quotations are set apart so that nobody mistakes them for mine:

> A page should be quiet enough to hear the author, and the author should be quiet enough to hear the reader leave.
>
> I made that one up, which is why there is no citation.

Real sources get real citations. John Nash needed two pages to change economics [@Nash1950, p. 48], and rather more to explain himself the year after; the pair is usually cited together [@Nash1950; @Nash1951]. The bracket syntax used here comes from Pandoc [@Macfarlane2006], and the habit of writing long technical things in plain text owes a good deal to Bookdown [@Xie2016].

## Interruptions

There are five kinds of callout. A post that needs all five needs an editor instead.

> [!TLDR]
> The whole post, for the reader who will not stay to hear it said.

> [!REMARK]
> Something true that did not fit in the sentence, and was too long for the margin.

> [!CAVEAT]
> Something that will go wrong. It has already gone wrong, to me, which is how I know.

> [!TAKEAWAY]
> The one line to keep if you keep only one. It may contain **emphasis**, `code`, and even $\alpha = 2/(s+1)$.

> [!QUESTION]
> When did a block like this one last tell you something the text around it had not? The comments are at the end.

## Numbers

Figures come in two temperaments. In a sentence, the 1950s should sit among the letters without shouting; in a table, digits should line up like people who have queued before. The numbers below are warm-up periods for the moving average that Hunter brought to quality control [@Hunter1986TheEW]: how many observations it takes before the first one is down to 1% of the weight.

| Span $s$ | Smoothing $\alpha$ | Warm-up $k$ | $k/s$ | Verdict |
|---------:|-------------------:|------------:|------:|:--------|
|       10 |             0.1818 |       22.95 |  2.29 | Brief   |
|       30 |             0.0645 |       69.05 |  2.30 | Tidy    |
|      100 |             0.0198 |      230.25 |  2.30 | Patient |
|    1,000 |             0.0020 |    2,302.58 |  2.30 | Monastic |

The same relationship, drawn. A curve makes the point faster than the table, but you cannot check a curve with a pencil.

![Warm-up period divided by span, rising quickly and then flattening near 2.3](/media/exponentially-weighted-moving-average/warmup-span-units.png "The warm-up period in units of the span. It settles near 2.3 and stays there.")

## Mathematics

Inline formulas have to behave like words: $e^{i\pi} + 1 = 0$ should not push the lines apart, and neither should $\sum_{k=0}^{n} r^k$, although it will try. Display formulas get the room they ask for. A type scale is a geometric sequence, so the sizes on a page can be written down rather than felt:

$$
\begin{align*}
f_n &= f_0 \, r^n \\
\frac{f_{n+1}}{f_n} &= r \quad \text{for every } n \in \mathbb{Z}
\end{align*} \tag{1}
$$

where $f_0$ is the body size and $r$ the ratio between neighbours. A slanted roman, the thing you get when a font has no italic, is a matrix too:

$$
\begin{pmatrix} x' \\ y' \end{pmatrix} =
\begin{pmatrix} 1 & \color{teal}{\tan\theta} \\ 0 & 1 \end{pmatrix}
\begin{pmatrix} x \\ y \end{pmatrix} \tag{2}
$$

Only the coloured term does any work. A true italic is a different drawing altogether, and Eq. (2) is what it looks like when nobody drew it.

## Code

Code keeps its line breaks, because in some languages they are the program. The highlighted lines are the ones worth reading:

```python title="scale.py" hl="4-5,9"
def type_scale(base: float, ratio: float, steps: range) -> dict[int, float]:
    """Font sizes in pixels, keyed by step; step 0 is body text."""
    sizes = {}
    for n in steps:
        sizes[n] = round(base * ratio**n, 2)
    return sizes


for step, size in type_scale(18, 1.2, range(-1, 4)).items():
    print(f"{step:+d}  {size:6.2f}px")
```

And one line that has no intention of fitting, so that we can see it scroll instead of wrap:

```sh
find content -name '*.md' -not -path '*/drafts/*' -print0 | xargs -0 grep --line-number --extended-regexp 'very|really|quite|basically|obviously|of course' | sort --field-separator=: --key=1,1 --key=2,2n
```

It searches for the words I should have deleted. Pressing <kbd>Ctrl</kbd> + <kbd>C</kbd> while it runs is considered cheating.

## Diagrams

Diagrams are drawn in the colour of the text, so they change with the theme and never arrive in a white box at midnight.

![Flowchart: input and patterns feed an algorithm, which produces the output](/media/machine-learning-the-art-of-guiding-computers/traditional-algorithm.svg "An algorithm, at the level of detail found in most pitch decks.")

---

## Small print

A horizontal rule, like the one above, says that the subject has changed and the author could not think of a transition. What remains are the parts that only show up when you look for them:

- **Abbreviations** explain themselves on request: <abbr title="Exponential moving average">EMA</abbr>, <abbr title="Mathematical Markup Language">MathML</abbr>.
- **Quotes** curl in the right direction, even in "a sentence that 'nests' them", and apostrophes don't get confused about it.
- **Dashes** come in lengths: a well-set hyphen, a range such as 48--49, and an interruption --- like so.
- **Notes** can sit close together[^near] without colliding[^nearer], or so the theory goes.

[^near]: This is the first of two neighbours.

[^nearer]: This is the second. If it overlaps the first, the theory has gone.

<details>
<summary>One last thing, folded away</summary>

Some details are better hidden until asked for. This one has nothing to add; it only wanted to show that it opens.

</details>

That is the entire inventory. If you read it to the end, you are the person I set it for.
