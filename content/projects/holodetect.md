---
title: Digital Holographic Microscopy
date: 2024-11-26
summary: In this post, I introduce my project where we develop a digital holographic microscope.
draft: true
aliases: [/blog/projects/holodetect]
---

Digital holography is a technique that allows the numerical reconstruction of the 3D volume from a 2D image capturing the interference pattern of coherent light scattered from the sample – called the hologram. Normal lighting conditions are not sufficient, the Sun emits incoherent light. But if we illuminate the sample with a laser it displays an unusual pattern (see examples below). It turns out, if we capture this pattern -- the amplitude of the light front at a plane -- then we can propagate it forward or backward numerically, simulating the light propagation. This enables reconstructing the space at different depths.

## Numerical refocusing

Once the hologram is recorded, it can be propagated numerically to any depth, so objects are brought into focus after the measurement, without moving the optics. Each animation below sweeps the reconstruction depth of a hologram: the interference fringes contract into a sharp image of the organism, then spread out again.

| Nematode | Rotifer | Spirulina |
|---|---|---|
| ![Reconstruction of a nematode moving through focus: blurred stripes sharpen into a thin, curved worm](/media/holodetect/nematode.webp) | ![Reconstruction of a rotifer moving through focus: concentric fringes sharpen into an oval body with a short foot](/media/holodetect/rotifer.webp) | ![Reconstruction of a spirulina filament moving through focus: a fringed band sharpens into a helix](/media/holodetect/spirulina.webp) |

| Haematococcus | Scenedesmus | Yeast |
|---|---|---|
| ![Reconstruction of a Haematococcus cell moving through focus: concentric rings sharpen into a round, textured cell](/media/holodetect/haematococcus.webp) | ![Reconstruction of a Scenedesmus colony moving through focus: a dark blur sharpens into a cluster of joined cells](/media/holodetect/scenedesmus.webp) | ![Reconstruction of a yeast cell moving through focus: concentric rings sharpen into a small round cell](/media/holodetect/yeast.webp) |

The recordings were made with the microscopes of [HoloDetect](https://holodetect.com), the startup that grew out of this project.

## Related publications

My work in the project is the deep learning side: turning holograms into images, classes and positions. The studies so far, in order of publication:

- **Bright-field image generation** [@Terbe2021]. We trained a CycleGAN to turn hologram reconstructions into images that look like bright-field microscopy. It learns from unpaired examples, so it also suits lensless and flow-through setups, where paired images are hard or impossible to collect.
- **Hologram classification with a 3D-CNN** [@Terbe2022]. Instead of classifying a single reconstructed plane, we propagate the hologram into a volume and feed that to a 3D network. It was more accurate than an equivalent 2D network, and more robust to slightly defocused inputs.
- **Hologram noise model** [@Terbe2024]. Long-running systems collect correlated noise in their images. We synthesize such coloured noise as a training augmentation, which improves classification of noisy holograms without losing accuracy on clean ones.
- **Automatic multifocusing** [@Terbe2026]. A single hologram can hold many objects at different depths. A coarse 3D search first locates them, then a neural network refines the focus of each one, fast enough for quasi-real-time use.
