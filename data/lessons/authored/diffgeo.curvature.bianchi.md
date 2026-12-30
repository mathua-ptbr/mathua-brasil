# Identidades de Bianchi

As identidades de Bianchi são restrições universais satisfeitas pelo tensor de curvatura de uma conexão métrica sem torção. A identidade algébrica reduz o número de componentes independentes e a identidade diferencial fornece a identidade contraída do tensor de Einstein.

## Definição

Para a conexão de Levi-Civita, a primeira identidade de Bianchi, ou identidade algébrica, é
\[R(X,Y)Z+R(Y,Z)X+R(Z,X)Y=0.\]
A segunda identidade de Bianchi, ou identidade diferencial, é
\[(\nabla_XR)(Y,Z)W+(\nabla_YR)(Z,X)W+(\nabla_ZR)(X,Y)W=0,\]
onde \(\nabla R\) é a derivada covariante do tensor de curvatura. Contraindo a segunda identidade em índices adequados, obtém-se
\[\operatorname{div}\operatorname{Ric}=\frac12dS,\]
onde \(S\) é a curvatura escalar e o divergente é tomado em relação à métrica riemanniana.

## Teorema e demonstração

**Teorema.** A identidade algébrica de Bianchi vale para toda conexão sem torção e implica que o espaço dos tensores de curvatura algébricos tem dimensão \(n^2(n^2-1)/12\). A identidade diferencial de Bianchi vale para a conexão de Levi-Civita e implica que o tensor de Einstein
\[G=\operatorname{Ric}-\frac12Sg\]
tem divergente nulo. Ambas as identidades são consequências da identidade de Jacobi para derivadas covariantes e das simetrias do tensor de curvatura.

**Esboço da demonstração.** Escreva o operador de curvatura como um comutador \(R(X,Y)=[\nabla_X,\nabla_Y]-\nabla_{[X,Y]}\). A identidade de Jacobi para as três derivações \(X,Y,Z\) aplicada a um campo vetorial \(W\) produz exatamente a soma cíclica da primeira identidade de Bianchi. Para a segunda identidade, aplique a mesma identidade cíclica de comutadores ao operador \(\nabla R\), lembrando que a conexão é sem torção e compatível com a métrica; ao expandir a soma cíclica das derivadas covariantes terceiras, os termos de colchetes de ordem inferior se cancelam. Contraindo a identidade diferencial com \(g\) e usando a simetria de pares, obtém-se \(\nabla^iR_{ij}=\frac12\nabla_jS\), que é a identidade do divergente para o Ricci. Somando o divergente de \(-\frac12Sg\), o termo da derivada escalar se cancela e resulta \(\operatorname{div}G=0\).

## Exemplo resolvido

Se dois termos cíclicos da primeira identidade de Bianchi são \(2W\) e \(5W\) para um vetor não nulo fixo \(W\), então \(2W+5W+C W=0\), logo o coeficiente de \(W\) no terceiro termo é \(C=-(2+5)=-7\). Para a segunda identidade contraída, se a derivada da curvatura escalar ao longo de uma direção é 8, então o divergente correspondente do Ricci é \(8/2=4\). Em uma variedade de dimensão 3, a contagem algébrica é \(3^2(3^2-1)/12=72/12=6\).

## Contraexemplo

Uma conexão com torção não nula não satisfaz a identidade algébrica de Bianchi na forma apresentada; a soma cíclica ganha termos de torção. Por exemplo, uma conexão arbitrária em coordenadas \(\Gamma^k_{ij}\) não simétrica em \(i,j\) produz um tensor de torção e a soma cíclica da curvatura é igual à derivada covariante da torção. Assim, a ausência de torção é uma hipótese genuína.

## Erros comuns

As identidades de Bianchi não são hipóteses extras impostas a variedades especiais; elas decorrem da definição de curvatura para a conexão de Levi-Civita. A segunda identidade é diferencial, não algébrica, e não obriga as componentes da curvatura em um ponto a satisfazer restrições pontuais adicionais além da primeira identidade.

## Conceitos relacionados

Baseia-se no tensor de curvatura. É usada nas equações de Einstein, na teoria de Chern-Weil e na topologia das classes características.
