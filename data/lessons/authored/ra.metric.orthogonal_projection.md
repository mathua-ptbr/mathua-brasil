# Projeção ortogonal

A projeção ortogonal encontra o ponto de um subespaço fechado mais próximo de um vetor dado. Em um espaço de Hilbert, o ponto mais próximo é único e o erro é ortogonal ao subespaço.

## Pontos mais próximos

Tome o subespaço \(M\) gerado por \((1,1)\) em \(\mathbb{R}^2\) e o ponto \(x = (2,0)\). O ponto mais próximo de \(M\) é \((1,1)\), e a distância é \(\sqrt{2} \approx 1,414\). Qualquer outro múltiplo de \((1,1)\) está mais distante, então o ponto mais próximo é único.

## O teorema da projeção

Para um subespaço fechado \(M\) de um espaço de Hilbert, todo \(x\) se decompõe de forma única como \(Px + (x - Px)\), com \(Px\) em \(M\) e \(x - Px\) ortogonal a \(M\). Aqui \(x - Px = (1,-1)\), cujo produto interno com \((1,1)\) é 0. A aplicação \(P\) é linear e tem norma no máximo 1.

## Expansões ortonormais

Com uma base ortonormal \(e_n\), a projeção sobre o subespaço gerado pelos primeiros \(N\) vetores é \(\sum_{n \le N} \langle x, e_n\rangle e_n\). Para \(x = (2,0)\) e \(e_1 = (1,1)/\sqrt{2}\), o coeficiente é \(\sqrt{2}\) e a projeção é \((1,1)\). Melhor aproximação e expansão de Fourier são a mesma operação.

A projeção substitui um vetor por sua sombra, e a ortogonalidade é o que faz da sombra o ponto mais próximo.
