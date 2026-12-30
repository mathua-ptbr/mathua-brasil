# Descrições lagrangiana e euleriana do escoamento

O movimento de um fluido pode ser observado acompanhando partículas materiais rotuladas ou observando posições espaciais fixas. A descrição lagrangiana acompanha $\mathbf{x}(\mathbf{X},t)$ de cada rótulo material $\mathbf{X}$, enquanto a descrição euleriana fornece o campo de velocidades $\mathbf{u}(\mathbf{x},t)$ em cada ponto do espaço. As duas descrições estão relacionadas por uma aplicação invertível com jacobiano suave, e a derivada material converte variações ao longo da trajetória de uma partícula em derivadas eulerianas.

## Descrição lagrangiana e trajetórias de partículas

Em uma descrição lagrangiana, um rótulo material $\mathbf{X}$ identifica cada partícula durante todo o tempo. Sua posição é $\mathbf{x}(\mathbf{X},t)$, sua velocidade é $\mathbf{u} = \partial\mathbf{x}/\partial t|_X$ e sua aceleração é $\partial^2\mathbf{x}/\partial t^2|_X$. Para o campo de velocidades linear unidimensional $u(x) = U_0 + cx$ com $x_0 = 1\text{ m}$ em $t = 0$, $U_0 = 2\text{ m/s}$, $c = 0.5\text{ s}^{-1}$ e $t = 1\text{ s}$, resolver $dx/dt = U_0 + cx$ dá $x(1) = 4.24\text{ m}$. A trajetória é curva no espaço-tempo porque a velocidade depende da posição.

## Campo euleriano e aceleração local

A descrição euleriana atribui $\mathbf{u}(\mathbf{x},t)$ a cada ponto espacial. Um campo escalar ou vetorial é calculado em uma coordenada fixa em vez de ao longo de uma trajetória, de modo que a derivada temporal local $\partial/\partial t|_x$ mede a variação em um ponto fixo. Para um campo estacionário $u(x) = ax + b$ com $a = 2\text{ s}^{-1}$, $b = 3\text{ m/s}$ e $x = 4\text{ m}$, a velocidade euleriana nesse ponto é $u = 2(4) + 3 = 11\text{ m/s}$. A derivada temporal local é zero porque $u$ não tem dependência temporal explícita.

## Aplicação lagrangiana-para-euleriana e inversa

Um movimento suave aplica rótulos em posições por $x = x(X,t)$. Se a aplicação for invertível, então a velocidade euleriana é $u(x,t) = \partial x/\partial t$ calculada em $X = X(x,t)$. Para a aplicação afim $x = X(1 + ct)$ com $c > -1/t$, a inversa é $X = x/(1 + ct)$ e a velocidade euleriana é $u = cX = cx/(1 + ct)$. Com $c = 0.1\text{ s}^{-1}$, $t = 2\text{ s}$ e $x = 1\text{ m}$, isso dá $u = 0.0833\text{ m/s}$. O jacobiano $\partial x/\partial X = 1 + ct$ deve permanecer positivo para que a aplicação continue bijetora.

## Definições e equações governantes

Seja $\mathbf{X}$ um rótulo material em uma configuração de referência e $\mathbf{x}(\mathbf{X},t)$ sua posição atual. A velocidade lagrangiana é $\mathbf{V}(\mathbf{X},t) = \partial\mathbf{x}/\partial t|_X$. A aplicação é admissível quando $J = \det(\partial\mathbf{x}/\partial\mathbf{X}) > 0$ e suave, de modo que $\mathbf{X}(\mathbf{x},t)$ existe localmente. O campo de velocidades euleriano é $\mathbf{u}(\mathbf{x},t) = \mathbf{V}(\mathbf{X}(\mathbf{x},t),t)$. Para o escoamento estacionário $u(x)$, as trajetórias das partículas são soluções de $dx/dt = u(x)$; as linhas de campo são curvas de nível da mesma EDO no espaço. Os dois pontos de vista coincidem apenas quando o campo é estacionário, caso em que as linhas de corrente e as trajetórias coincidem.

## Dedução

Derive a aplicação inversa $\mathbf{X}(\mathbf{x},t)$ ao longo de uma trajetória de partícula. Como $X(x(X,t),t) = X$ é constante para um rótulo fixo, a regra da cadeia dá $\partial_t X|_x + (\mathbf{u}\cdot\nabla)X = 0$. Aplicando essa identidade a qualquer componente da velocidade lagrangiana, obtém-se a derivada material $D\mathbf{u}/Dt = \partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}$ em variáveis eulerianas. Para $u(x) = U_0 + cx$, separar as variáveis em $dx/(U_0 + cx) = dt$ dá $\ln((U_0+cx)/(U_0+cx_0)) = ct$, que é a trajetória exponencial usada acima. Para a aplicação afim $x = X(1+ct)$, a derivação direta dá $u = \partial_t x|_X = cX$ e, eliminando $X$, obtém-se $u = cx/(1+ct)$.

## Exemplo resolvido

Uma partícula liberada em $x_0 = 1\text{ m}$ se move no campo estacionário $u(x) = 2 + 0.5x$ com $u$ em m/s e $x$ em m. Encontre sua posição e velocidade em $t = 1\text{ s}$ e a velocidade euleriana nessa posição.
1. Trajetória lagrangiana: $x(t) = (x_0 + U_0/c)e^{ct} - U_0/c = (1 + 2/0.5)e^{0.5} - 4 = 4.24\text{ m}$.
2. Velocidade lagrangiana: $u = 2 + 0.5(4.24) = 4.12\text{ m/s}$.
3. Avaliação euleriana: substituir $x = 4.24\text{ m}$ em $u(x)$ dá o mesmo $4.12\text{ m/s}$, como deve ser, pois o campo é estacionário.

## Contraexemplo

Um campo euleriano $u(x,t) = 2t$ não tem dependência espacial. Um estudante que trata $u$ como constante ao longo de uma partícula e escreve $x = (2t)t = 2t^2$ obtém a resposta correta aqui, mas repetir o método para $u(x,t) = 2xt$ falha porque a partícula se move por um campo de velocidades variável. Tratar um campo euleriano fixo como velocidade lagrangiana sem resolver $dx/dt = u(x,t)$ é o contraexemplo para a substituição descuidada.

## Erro comum

A confusão mais comum é ler $\partial u/\partial t$ em um ponto fixo como a aceleração da partícula. Em escoamento não estacionário ou espacialmente variável, a partícula também se move para locais com velocidades diferentes, de modo que a aceleração total é $\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}$, e não apenas a derivada euleriana local.

## Conceitos relacionados

Esta aula se baseia em A hipótese do contínuo e o número de Knudsen e em Posição, velocidade e aceleração. Ela fornece a base para a derivada material e para linhas de corrente, trajetórias e linhas de emissão.
