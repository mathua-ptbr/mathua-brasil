# Teorema de Van Kampen

O grupo fundamental de uma união pode ser montado a partir das partes, desde que
a interseção seja bem comportada. O teorema de Van Kampen diz: se \(X = U \cup V\) com \(U, V\)
abertos e conexos por caminhos e \(U \cap V\) conexo por caminhos, então \(\pi_1(X)\) é
gerado por \(\pi_1(U)\) e \(\pi_1(V)\) em conjunto, com uma relação forçando
cada laço da interseção a significar a mesma coisa em ambos os lados.

## Enunciado e preparação

Fixe um ponto base \(x_0 \in U \cap V\). As inclusões induzem homomorfismos
\(\pi_1(U) \to \pi_1(X)\) e \(\pi_1(V) \to \pi_1(X)\). Van Kampen: todo laço
em \(X\) se fatora (a menos de homotopia) em pedaços que alternam entre \(U\) e
\(V\), de modo que esses dois mapas, em conjunto, são sobrejetores sobre \(\pi_1(X)\). O núcleo é
gerado por elementos \(i_U(g) \, i_V(g)^{-1}\) para
\(g \in \pi_1(U \cap V)\): um laço que vive na interseção deve ser lido da mesma forma
quer visto a partir de \(U\), quer a partir de \(V\).

A conexidade por caminhos da interseção é essencial. Sem ela, as partes
podem se juntar de maneiras que nenhuma relação controla, e a conclusão falha.

## União de circunferências

Seja \(X = S^1 \vee S^1\) o oito: duas circunferências unidas em um ponto.
Engrosse levemente cada circunferência para obter abertos \(U, V\) de modo que cada
uma se retraia por deformação sobre uma circunferência e \(U \cap V\) seja contrátil. Então
\(\pi_1(U) \cong \mathbb{Z} = \langle a \rangle\),
\(\pi_1(V) \cong \mathbb{Z} = \langle b \rangle\), e a interseção
não contribui com relações. Van Kampen fornece
\(\pi_1(X) \cong \langle a, b \rangle\), o **grupo livre sobre dois geradores**:
palavras em \(a^{\pm 1}, b^{\pm 1}\) sem relações, onde \(ab \neq ba\).

## Cálculo de grupos fundamentais

O toro \(T = S^1 \times S^1\) é um quadrado com lados opostos colados. Remover
um ponto interior deixa uma união de duas circunferências, com \(\pi_1\) livre sobre os
laços das arestas \(a, b\). Recolocar o ponto de volta mata exatamente o laço comutador
\(aba^{-1}b^{-1}\) que dá a volta ao redor do ponto removido. Van Kampen fornece
\(\pi_1(T) \cong \langle a, b \mid aba^{-1}b^{-1} = 1 \rangle \cong \mathbb{Z} \times \mathbb{Z}\).

O padrão se generaliza: um complexo celular com um único vértice tem \(\pi_1\) livre sobre
suas arestas, a menos de uma relação por 2-célula anexada. É assim que apresentações
de grupos fundamentais são lidas diretamente de um espaço.
