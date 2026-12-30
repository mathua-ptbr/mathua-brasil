# Cohomologia de de Rham

A cohomologia de de Rham detecta buracos com cálculo: integre formas diferenciais
sobre ciclos e pergunte quais integrais são forçadas pela topologia e não pela
escolha da forma. Em uma variedade diferenciável \(M\), uma \(k\)-forma \(\omega\) associa a
cada ponto uma aplicação \(k\)-linear alternada sobre vetores tangentes; a derivada
exterior \(d: \Omega^k \to \Omega^{k+1}\) estende gradiente, rotacional e
divergente a todos os graus com a regra de ouro \(d^2 = 0\).

## Formas Fechadas e Formas Exatas

Uma forma é **fechada** se \(d\omega = 0\) e **exata** se \(\omega = d\eta\) para
algum \(\eta\). Toda forma exata é fechada (\(d^2 = 0\)), mas a recíproca falha
exatamente onde a variedade tem buracos. O **lema de Poincaré** diz que a recíproca
vale localmente: em qualquer aberto contrátil (uma bola, todo o
\(\mathbb{R}^n\)), toda forma fechada é exata.

## Um Buraco que Você Pode Integrar

A forma angular \(d\theta = (-y\,dx + x\,dy)/(x^2+y^2)\) em
\(\mathbb{R}^2 \setminus \{0\}\) é fechada mas não exata: sua integral sobre a
circunferência unitária é \(2\pi\), enquanto a integral de qualquer forma exata sobre um
laço fechado é 0 pelo teorema de Stokes. A punctura é o que faz a diferença.

## Grupos de Cohomologia

O **\(k\)-ésimo grupo de de Rham** é
\(H^k_{dR}(M) = \{\text{$k$-formas fechadas}\} / \{\text{$k$-formas exatas}\}\),
formas fechadas módulo as triviais.
\(H^0_{dR}(M) \cong \mathbb{R}^c\) onde \(c\) é o número de componentes
conexas (as 0-formas fechadas são funções localmente constantes). Para a circunferência,
\([d\theta]\) gera \(H^1_{dR}(S^1) \cong \mathbb{R}\): um buraco independente,
medido por integrais de número de enrolamento. O teorema de de Rham identifica esses
grupos com a cohomologia singular sobre \(\mathbb{R}\), de modo que o cálculo enxerga os mesmos
buracos que a combinatória.
