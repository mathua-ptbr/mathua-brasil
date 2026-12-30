# Subespaços projetivos e incidência

Subespaços projetivos são as imagens de subespaços lineares do espaço vetorial ambiente. Sua dimensão é uma unidade menor que a dimensão do espaço vetorial, um deslocamento que faz com que os invariantes de interseção se comportem de maneira diferente da álgebra linear afim. A incidência entre subespaços projetivos é regida pela contagem de dimensões e, sobre corpos finitos, os subespaços projetivos fornecem contagens exatas de pontos e verificações concretas das desigualdades de incidência.

## Definições e hipóteses

Seja $k$ um corpo e seja $W\subset k^{n+1}$ um subespaço linear não nulo de dimensão $r+1$. O subespaço projetivo associado a $W$ é
$$\mathbb{P}(W)=\{[x]:x\in W\setminus\{0\}\}\subset\mathbb{P}^n_k,$$
e tem dimensão projetiva $r$. Equivalentemente, um subespaço projetivo é o lugar geométrico dos zeros comuns em $\mathbb{P}^n_k$ de uma lista finita de formas lineares homogêneas de posto $n-r$.

**Definição.** A codimensão de $\mathbb{P}(W)$ em $\mathbb{P}^n_k$ é $n-r$. O hiperplano é o caso $r=n-1$. Dois subespaços projetivos são incidentes quando sua interseção é não vazia. Um ponto $[x]$ pertence a $\mathbb{P}(W)$ precisamente quando o vetor homogêneo $x$ pertence a $W$.

## Teorema e demonstração

**Teorema.** Sejam $L_1=\mathbb{P}(W_1)$ e $L_2=\mathbb{P}(W_2)$ subespaços projetivos de $\mathbb{P}^n_k$ com dimensões $r$ e $s$. Se sua interseção é não vazia, então
$$\dim(L_1\cap L_2)\ge r+s-n.$$
Em particular, quaisquer duas retas projetivas em $\mathbb{P}^2_k$ se encontram, enquanto em $\mathbb{P}^3_k$ as retas podem ser disjuntas. Sobre $\mathbb{F}_q$, um subespaço projetivo de dimensão $r$ tem $(q^{r+1}-1)/(q-1)=1+q+\dots+q^r$ pontos.

**Esboço da demonstração.** A interseção $\mathbb{P}(W_1)\cap\mathbb{P}(W_2)=\mathbb{P}(W_1\cap W_2)$ quando $W_1\cap W_2\neq\{0\}$. Pela fórmula da dimensão para subespaços vetoriais,
$$\dim(W_1\cap W_2)=\dim W_1+\dim W_2-\dim(W_1+W_2)\ge (r+1)+(s+1)-(n+1)=r+s+1-n.$$
Subtraindo um pela projetivização, obtém-se $\dim\mathbb{P}(W_1\cap W_2)\ge r+s-n$. Quando $r=s=1$ e $n=2$, o limite inferior é 0, de modo que a interseção não pode ser vazia. A contagem de pontos sobre corpos finitos repete a contagem do espaço vetorial a partir do espaço projetivo dentro da dimensão $r$. Essa derivação mostra o "mais um" extra que distingue a incidência projetiva da incidência afim de subespaços vetoriais.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $\mathbb{P}^2_k$, as duas retas $L_1=V(x_0)$ e $L_2=V(x_1)$ são definidas por equações lineares homogêneas de posto um cada. Sua interseção exige $x_0=x_1=0$, logo é o único ponto $[0:0:1]$ de dimensão 0. Sobre $\mathbb{F}_3$, a reta $L_1=V(x_0)$ tem dimensão projetiva 1, portanto $(3^2-1)/(3-1)=4$ pontos, a saber, $[0:1:0],[0:0:1],[0:1:1],[0:1:2]$.

**Contraexemplo.** A afirmação de que quaisquer dois subespaços projetivos de dimensão positiva se encontram falha em $\mathbb{P}^3_k$. Sejam $L_1=V(x_0,x_1)$ e $L_2=V(x_2,x_3)$. Um ponto na interseção teria todas as quatro coordenadas nulas, o que não é um ponto projetivo, logo $L_1\cap L_2=\emptyset$. Aqui a desigualdade de dimensão fornece $1+1-3=-1$, o que permite o vazio e não exige um ponto.

**Erro comum.** Um estudante pode contar as equações que definem um subespaço projetivo sem o deslocamento de dimensão e concluir que $r$ formas lineares homogêneas independentes definem a dimensão $n-r+1$. De fato, $n+1$ variáveis homogêneas com $r$ condições lineares independentes deixam dimensão vetorial $n+1-r$ e dimensão projetiva $n-r$. Para um único hiperplano em $\mathbb{P}^2$, a resposta é $2-1=1$, uma reta projetiva, e não dimensão dois.

## Conceitos relacionados

Esta aula se baseia em espaço projetivo e variedades lineares. Ela conduz à incidência de Bézout, aos sistemas lineares e à geometria das seções hiperplanas de variedades projetivas.
