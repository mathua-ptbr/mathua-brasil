# Cones e limites categóricos

Um cone sobre um diagrama é uma família de morfismos compatíveis de um vértice para cada objeto do diagrama. Um limite é um cone universal, o melhor vértice pelo qual todo outro cone se fatora de modo único. Produtos, igualadores e pullbacks são limites especiais, e os cones empacotam as condições de compatibilidade para formas arbitrárias. Esta aula define cones, conta-os para diagramas discretos e cospans e prova a unicidade dos limites.

## Definição e notação

Seja $D:I\to\mathcal{C}$ um diagrama, isto é, um funtor de uma categoria de índices pequena $I$ para $\mathcal{C}$. Um **cone** sobre $D$ com vértice $A$ é uma família de morfismos $\lambda_i:A\to D(i)$ para objetos $i$ de $I$ tal que $D(u)\circ\lambda_i=\lambda_j$ para todo morfismo $u:i\to j$ em $I$. Um **limite** é um cone $(L,\lambda_i)$ tal que todo cone $(A,\mu_i)$ se fatora de modo único através dele: existe um único $h:A\to L$ com $\lambda_i\circ h=\mu_i$ para todo $i$.

## Cones sobre um diagrama

Para uma categoria de índices discreta com $n$ objetos e nenhum morfismo além das identidades, um cone com vértice $A$ em um diagrama de $n$ conjuntos, cada um de tamanho $k$, é simplesmente uma escolha independente de uma função $A\to D(i)$ para cada $i$. Se $|A|=a$, cada função tem $k^a$ escolhas, então o número de cones é $(k^a)^n=k^{an}$. A compatibilidade com os morfismos da categoria de índices imporia equações que reduziriam essa contagem.

## Cones sobre cospans

Para um cospan $X\to Z\leftarrow Y$ de conjuntos em que as fibras de ambos os mapas sobre cada um dos $c$ pontos da base têm tamanhos $p$ e $q$, um cone a partir de um vértice unitário é um par de elementos $(x,y)$ com a mesma imagem em $Z$. Sobre cada ponto da base há $p\cdot q$ tais pares, então o número de cones é $cpq$. O cone universal desse tipo é o pullback.

## Limites de diagramas discretos

O limite de um diagrama discreto de $n$ conjuntos, cada um de cardinalidade $k$, é o seu produto, com cardinalidade $k^n$. Seus elementos são exatamente as tuplas que escolhem um elemento de cada conjunto, e os mapas de projeção fornecem o cone limite. De modo mais geral, limites sobre um diagrama de conjuntos são calculados como famílias compatíveis de elementos, um em cada $D(i)$, que coincidem ao longo de todo morfismo da categoria de índices.

## Teorema e esboço de prova

**Teorema.** Os limites são únicos a menos de isomorfismo único, e um cone $(L,\lambda_i)$ é um limite exatamente quando todo cone se fatora de modo único através dele.

- Prova. A unicidade é provada pelo argumento usual dos dois cones: se $(L,\lambda_i)$ e $(L',\lambda'_i)$ são limites, a propriedade universal de $L$ aplicada a $L'$ dá $u:L'\to L$ com $\lambda_i\circ u=\lambda'_i$, e a propriedade de $L'$ dá $v:L\to L'$ com $\lambda'_i\circ v=\lambda_i$. Então $\lambda_i\circ u\circ v=\lambda_i$ e $\lambda'_i\circ v\circ u=\lambda'_i$, e a unicidade das fatorações dá $u\circ v=1_L$ e $v\circ u=1_{L'}$. A afirmação de caracterização é simplesmente a definição de cone limite.

## Exemplo resolvido

Em $\mathbf{Set}$, um cone de um vértice com 2 elementos em um diagrama discreto de 3 conjuntos, cada um de tamanho 4, tem $(4^2)^3=4^6=4096$ escolhas. Um cone de um vértice unitário em um cospan com 3 pontos da base e fibras de tamanhos 2 e 5 tem $3\cdot2\cdot5=30$ escolhas. O limite de um diagrama discreto de 4 conjuntos, cada um de tamanho 3, tem $3^4=81$ elementos.

## Contraexemplo e erro comum

Nem todo cone é um cone limite. Para um diagrama discreto de 2 conjuntos, cada um com 3 elementos, um cone de um vértice unitário é um par de elementos, dos quais há 9. Esses cones unitários são os elementos do produto, mas apenas o cone de projeção a partir do produto de 9 elementos é o limite; escolher um par particular como vértice dá um cone que não é universal, porque a maioria dos outros pares não se fatora através dele.

### Erro comum

Um erro comum é definir um limite apenas para diagramas discretos e esquecer as equações de compatibilidade para formas não discretas. Para um cospan, um cone candidato exige $f\circ \lambda_X=g\circ \lambda_Z$, e não apenas mapas arbitrários nos três objetos. Omitir as equações dá um cone sobre o diagrama errado, a saber, o discreto.

## Conceitos relacionados

Esta aula se apoia em propriedades universais e produtos. Ela leva a colimites, completude e cocompletude de categorias e preservação de limites por funtores.
