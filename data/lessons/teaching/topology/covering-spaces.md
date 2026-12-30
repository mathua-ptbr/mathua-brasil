# Espaços de Recobrimento

Um espaço de recobrimento desenrola um espaço do mesmo modo que uma escada em caracol desenrola um círculo:
localmente ele parece idêntico, globalmente pode ser muito mais simples. O exemplo modelo
é a aplicação exponencial \(p: \mathbb{R} \to S^1\) dada por
\(p(t) = (\cos 2\pi t, \sin 2\pi t)\), que enrola a reta em torno do círculo
uma vez por intervalo unitário.

## Vizinhanças Uniformemente Cobertas

Uma aplicação \(p: E \to B\) é um **recobrimento** se todo \(x \in B\) tem uma vizinhança
\(U\) cuja pré-imagem \(p^{-1}(U)\) é uma união disjunta de conjuntos abertos, cada um aplicado
homeomorficamente sobre \(U\) por \(p\). Cada uma dessas folhas se parece exatamente com \(U\).

Para \(p(t) = (\cos 2\pi t, \sin 2\pi t)\), qualquer arco \(U \subset S^1\) mais curto que
o círculo completo se levanta em intervalos disjuntos
\(\dots, (a-1, b-1), (a, b), (a+1, b+1), \dots\), um por volta. A fibra
\(p^{-1}(x)\) sobre qualquer ponto é
uma cópia de \(\mathbb{Z}\). Um recobrimento com fibras de \(n\) pontos é chamado
**de \(n\) folhas**; o círculo também tem um recobrimento conexo de 2 folhas
\(z \mapsto z^2\).

## Levantamento de Caminhos

Os recobrimentos são valorizados por uma propriedade: **caminhos e homotopias se levantam de forma única**.
Dado um caminho \(\gamma\) em \(B\) e um levantamento inicial \(\tilde{x}_0 \in E\), existe
exatamente um caminho levantado \(\tilde{\gamma}\) em \(E\) com
\(p \circ \tilde{\gamma} = \gamma\). Homotopias de caminhos também se levantam, de modo que o
ponto final de um laço levantado depende apenas da classe de homotopia do laço.

Consequência: um laço em \(B\) se levanta a um laço em \(E\) exatamente quando sua classe
está no subgrupo \(p_*(\pi_1(E)) \subseteq \pi_1(B)\). Para o recobrimento exponencial,
o laço que dá \(n\) voltas se levanta ao caminho de 0 a \(n\),
que se fecha apenas para \(n = 0\). Esta é a demonstração padrão de que
\(\pi_1(S^1) \cong \mathbb{Z}\).

## Transformações de Recobrimento e Classificação

Uma **transformação de recobrimento** é um homeomorfismo \(d: E \to E\) com
\(p \circ d = p\): uma simetria que permuta as folhas. Para
\(p: \mathbb{R} \to S^1\) estas são as translações inteiras
\(t \mapsto t + n\), de modo que o grupo de recobrimento é \(\mathbb{Z}\), coincidindo com
\(\pi_1(S^1)\).

Em geral, os recobrimentos conexos de um espaço adequado \(B\) são classificados por
subgrupos de \(\pi_1(B)\) a menos de conjugação: todo subgrupo ocorre, e o
**recobrimento universal** simplesmente conexo corresponde ao subgrupo trivial. A
2-esfera \(S^2\) é simplesmente conexa, de modo que todo recobrimento de \(S^2\) é um
homeomorfismo. O espaço projetivo real \(\mathbb{RP}^n\) tem recobrimento universal
\(S^n\) com grupo de recobrimento \(\mathbb{Z}/2\).
