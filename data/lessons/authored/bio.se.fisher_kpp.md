# Ondas viajantes de reação-difusão de Fisher-KPP

A equação de Fisher-KPP combina o crescimento logístico populacional com a difusão espacial aleatória. Ela descreve como uma espécie se espalha para um habitat vazio como uma frente viajante que se move a uma velocidade constante. A velocidade mínima é determinada pela taxa de crescimento linear próximo à densidade zero e pelo coeficiente de difusão, e a frente deixa o crescimento logístico atrás de si.

## Hipóteses do modelo

Seja $u(x,t)\in[0,1]$ a densidade populacional normalizada na posição $x\in\mathbb{R}$ e no tempo $t\ge 0$. A difusão tem coeficiente $D>0$ com unidades de comprimento ao quadrado por tempo. O crescimento logístico local tem taxa intrínseca $r>0$ com unidades de inverso do tempo e capacidade de suporte normalizada em um. A equação de Fisher-KPP é $\frac{\partial u}{\partial t}=D\frac{\partial^2 u}{\partial x^2}+r u(1-u)$. O espaço é unidimensional e homogêneo, a difusão é fickiana e a população está bem misturada localmente, sem advecção nem efeito Allee.

## Equação de reação-difusão de Fisher-KPP

A equação é $u_t=D u_{xx}+r u(1-u)$. O termo de reação $r u(1-u)$ é positivo para $0<u<1$ e negativo para $u>1$, de modo que $u=0$ e $u=1$ são equilíbrios espacialmente uniformes. Linearizando em torno do estado vazio $u=0$, obtém-se $u_t\approx D u_{xx}+r u$, que tem modos de crescimento positivos em comprimentos de onda longos em um domínio ilimitado. A densidade $u=0$ é instável e $u=1$ é estável a perturbações locais. Uma onda viajante é uma solução da forma $u(x,t)=U(z)$ com $z=x-ct$ movendo-se a velocidade constante $c>0$ em direção ao habitat desocupado à direita. Substituindo, obtém-se $-cU'=D U''+rU(1-U)$, ou $D U''+cU'+rU(1-U)=0$ com condições de contorno $U(-\infty)=1$ e $U(+\infty)=0$.

## Dedução

### Ondas viajantes e velocidade mínima

Linearize a EDO da onda viajante próximo à borda dianteira $U=0$. Desprezando o termo não linear, obtém-se $D U''+cU'+rU=0$. Buscando modos exponenciais $U(z)=e^{-\lambda z}$ com $\lambda>0$ para decaimento quando $z\to\infty$, obtém-se $D\lambda^2-c\lambda+r=0$. Raízes reais positivas exigem que o discriminante satisfaça $c^2-4Dr\ge 0$, logo $c\ge 2\sqrt{Dr}$. O limiar exato $c^*=2\sqrt{Dr}$ é a velocidade mínima da onda: para $c\ge c^*$ existem ondas viajantes monótonas, e para uma condição inicial positiva de suporte compacto a velocidade assintótica de espalhamento é igual a $c^*$. Em $c=c^*$ a raiz dupla é $\lambda=r/c^*=\sqrt{r/D}$, de modo que a borda dianteira decai como $e^{-\sqrt{r/D}\,z}$. Crescimento mais rápido ou difusão mais forte aumentam a velocidade, com $c^*$ escalando como a raiz quadrada do produto $Dr$.

## Escala de comprimento de difusão-reação

O equilíbrio entre difusão e crescimento define um comprimento característico $\ell=\sqrt{D/r}$ e um tempo $\tau=1/r$, de modo que a reescala adimensional $x=\ell\xi$ e $t=\tau s$ converte a equação de Fisher-KPP em $u_s=u_{\xi\xi}+u(1-u)$. Nessas unidades, a velocidade mínima da onda é 2 em coordenadas adimensionais, correspondendo a $c^*=2\ell/\tau=2\sqrt{Dr}$ em unidades dimensionais. A largura da frente é da ordem de $\ell=\sqrt{D/r}$: difusão mais forte alarga a região de transição, enquanto crescimento mais rápido a torna mais estreita. Após um tempo $t$, a frente avançou aproximadamente uma distância $x(t)=c^* t=2\sqrt{Dr}\,t$ uma vez que a onda assintótica se formou.

## Exemplo resolvido

Tome $D=2$ mm$^2$/dia e $r=0{,}5$ por dia. A velocidade mínima da onda é $c^*=2\sqrt{2\cdot 0{,}5}=2\sqrt{1}=2$ mm/dia. O comprimento característico é $\ell=\sqrt{D/r}=\sqrt{2/0{,}5}=\sqrt{4}=2$ mm. Após $t=10$ dias, a frente assintótica avançou cerca de $x=c^* t=2\cdot 10=20$ mm. Se $D$ for quadruplicado para 8 mm$^2$/dia enquanto $r$ permanece $0{,}5$ por dia, a nova velocidade é $2\sqrt{8\cdot 0{,}5}=2\sqrt{4}=4$ mm/dia, dobrando a velocidade porque $c^*$ escala com $\sqrt{D}$.

## Contraexemplo e limitações

A fórmula da velocidade mínima pressupõe uma frente puxada, impulsionada pelo termo de crescimento linear próximo à densidade zero, crescimento logístico com $r>0$ independente da densidade e difusão homogênea unidimensional. Para uma frente empurrada, como quando o crescimento tem um efeito Allee, a velocidade depende do termo de reação não linear completo e pode ser menor ou maior que $2\sqrt{Dr}$. Em duas ou três dimensões, a geometria da frente muda e a curvatura afeta a propagação. Dispersão de longo alcance, habitat heterogêneo ou deriva climática quebram a onda simples de velocidade constante. Por fim, uma condição inicial de suporte compacto em toda a reta se aproxima de $c^*$ assintoticamente; um fragmento finito em um domínio limitado pode preencher o espaço disponível antes que uma onda viajante se desenvolva.

### Erro comum

Os estudantes frequentemente usam $c^*=\sqrt{Dr}$ em vez de $2\sqrt{Dr}$, perdendo um fator de dois proveniente do discriminante da equação característica. Outro erro é concluir que um crescimento mais rápido sempre aumenta a velocidade da frente linearmente; como a velocidade depende de $\sqrt{r}$, quadruplicar $r$ apenas dobra $c^*$. Por fim, podem pensar que a difusão sozinha espalha a população a uma velocidade que cresce com o tempo; em Fisher-KPP a frente se move a uma velocidade assintótica constante após um transiente inicial.

## Conceitos relacionados

Esta aula se apoia na equação logística e na equação do calor. Ela conduz à quimiotaxia, aos padrões de Turing e ao espalhamento espacial em ecologia e epidemiologia.
