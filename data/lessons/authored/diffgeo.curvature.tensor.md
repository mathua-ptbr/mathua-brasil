# Tensor de curvatura em uma variedade

O tensor de curvatura de Riemann mede a falha das derivadas covariantes em comutar. Suas simetrias codificam a compatibilidade com a métrica e a ausência de torção e reduzem suas componentes independentes a uma única função escalar na teoria de superfícies.

## Definição

Para a conexão de Levi-Civita $\nabla$ de uma variedade riemanniana $(M,g)$, o endomorfismo de curvatura de Riemann é
$$R(X,Y)Z=\nabla_X\nabla_YZ-\nabla_Y\nabla_XZ-\nabla_{[X,Y]}Z.$$
Ele é $C^\infty(M)$-multilinear em $X,Y,Z$, logo é um tensor $(1,3)$. Baixando o índice superior com $g$ obtém-se $R(X,Y,Z,W)=g(R(X,Y)Z,W)$. A convenção de sinal é a da fórmula exibida. Em uma variedade diferenciável de dimensão $n\ge1$, o tensor está definido em todos os campos vetoriais diferenciáveis.

## Teorema e demonstração

**Teorema.** O tensor de curvatura com o índice baixado satisfaz
$$R(X,Y,Z,W)=-R(Y,X,Z,W)=-R(X,Y,W,Z)=R(Z,W,X,Y),$$
e a primeira identidade de Bianchi
$$R(X,Y)Z+R(Y,Z)X+R(Z,X)Y=0.$$
Em dimensão $n$, o espaço dos tensores de curvatura algébricos tem dimensão $n^2(n^2-1)/12$. Uma métrica riemanniana é localmente plana se e somente se $R=0$ identicamente.

**Esboço da demonstração.** A multilinearidade decorre da regra de Leibniz para $\nabla$ e das propriedades do comutador; ao calcular em $fX$ ocorre cancelamento dos termos com derivadas. A antissimetria no primeiro par é imediata da definição, e a compatibilidade com a métrica fornece a antissimetria no último par, pois $g(R(X,Y)Z,W)=-g(R(X,Y)W,Z)$. A simetria entre os pares e a identidade algébrica de Bianchi decorrem de expandir as segundas derivadas de $g$ em coordenadas normais e usar a identidade de Jacobi para os comutadores. Contar as componentes independentes significa selecionar uma forma bilinear simétrica no espaço $\Lambda^2T_p^*M$ com valores em $\Lambda^2T_p^*M$ satisfazendo a condição de traço de Bianchi; o cálculo da dimensão fornece $\binom n2^2-\binom n4$ menos a relação de Bianchi, o que se simplifica para $n^2(n^2-1)/12$. A curvatura nula torna a conexão plana pelo teorema de Frobenius aplicado ao fibrado de referenciais, e uma métrica plana localmente isométrica ao espaço euclidiano tem curvatura nula.

## Exemplo resolvido

Em dimensão $n=4$, o número de componentes independentes da curvatura é
$$\frac{4^2(4^2-1)}{12}=\frac{16\cdot15}{12}=20.$$
Para um espaço de curvatura seccional constante $K$, o endomorfismo de curvatura é $R(X,Y)Z=K(g(Y,Z)X-g(X,Z)Y)$. Em dimensão 2 há apenas uma componente independente, e a equação de Gauss a identifica com a curvatura gaussiana $K$; para a esfera unitária $K=1$ e $R(e_1,e_2)e_2=e_1$.

## Contraexemplo

Uma conexão com torção não nula não precisa satisfazer a simetria entre os pares nem a identidade algébrica de Bianchi na forma enunciada; essas identidades usam a ausência de torção e a compatibilidade com a métrica. Além disso, em coordenadas polares no plano plano alguns coeficientes de conexão são não nulos e variam, mas todas as componentes de $R$ se anulam após o cálculo pela fórmula completa, de modo que a presença de símbolos de Christoffel não nulos não implica curvatura não nula.

## Erros comuns

O anulamento de $R$ em um único ponto não torna a variedade plana nas proximidades desse ponto; as derivadas da curvatura também importam e termos de ordem superior não nulos podem aparecer. Além disso, a ordem dos índices em $R(X,Y)Z$ é fixada por convenção; alterá-la muda os sinais na identidade de Bianchi e nas fórmulas de curvatura seccional.

## Conceitos relacionados

Baseia-se na conexão de Levi-Civita. Conduz à curvatura seccional, à curvatura de Ricci, à curvatura escalar e às identidades de Bianchi.
