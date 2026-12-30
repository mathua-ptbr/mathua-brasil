# Circulação de fluidos e teorema de Stokes

A circulação é a integral de linha da velocidade ao longo de uma curva fechada, $\Gamma = \oint_C \mathbf{u}\cdot d\mathbf{l}$. Ela mede o movimento de rotação líquido do fluido dentro do laço e tem unidades de comprimento ao quadrado por tempo. O teorema de Stokes iguala a circulação ao longo de uma curva fechada simples ao fluxo da vorticidade através de qualquer superfície que a tenha como bordo, ligando uma integral de laço global a uma propriedade local do campo.

## Circulação ao longo de um contorno circular

Para uma velocidade puramente azimutal $v_\theta(r)$, integrar ao longo de um círculo de raio $r$ dá $\Gamma = 2\pi r v_\theta(r)$. Para $v_\theta = ar + b/r$ com $a = 0,5\text{ s}^{-1}$, $b = 2\text{ m}^2/\text{s}$ e $r = 2\text{ m}$, $v_\theta = 0,5(2) + 2/2 = 2\text{ m/s}$, logo $\Gamma = 2\pi(2)(2) = 8\pi = 25,13\text{ m}^2/\text{s}$. O termo $ar$ contribui com $2\pi ar^2$ e o termo $b/r$ contribui com a constante $2\pi b$. Um vórtice potencial tem $a = 0$ e a mesma circulação para todo círculo centrado em seu núcleo.

## Teorema de Stokes e fluxo de vorticidade

O teorema de Stokes afirma que $\Gamma = \oint_C \mathbf{u}\cdot d\mathbf{l} = \int_S (\nabla\times\mathbf{u})\cdot d\mathbf{A}$. Para um campo com simetria axial com $\omega_z = a + br^2$, $a = 2\text{ s}^{-1}$, $b = 0,5\text{ s}^{-1}\text{m}^{-2}$ e um disco de raio $R = 2\text{ m}$, a circulação é $\Gamma = \int_0^R (a + br^2)2\pi r\,dr = \pi a R^2 + (\pi/2)bR^4 = 8\pi + 4\pi = 12\pi = 37,70\text{ m}^2/\text{s}$. O núcleo do vórtice contribui apenas com a porção de vorticidade que está de fato dentro do laço.

## Circulação ao longo de um laço retangular

Para o campo de cisalhamento linear $u = ay$ e $v = bx$ com $a = 0,5\text{ s}^{-1}$ e $b = 1,5\text{ s}^{-1}$, a vorticidade é uniforme, $\omega_z = b - a = 1,0\text{ s}^{-1}$. Um retângulo de largura $W = 2\text{ m}$ e altura $H = 3\text{ m}$ tem, portanto, circulação $\Gamma = \omega_z W H = 6\text{ m}^2/\text{s}$. A integração de linha direta ao longo dos quatro lados dá o mesmo total porque as contribuições das arestas horizontais se cancelam entre o topo e a base, e as arestas verticais se cancelam exceto pelas taxas de cisalhamento desiguais.

## Definições e equações governantes

Seja $C$ uma curva fechada simples, suave por partes, com orientação, e $S$ uma superfície suave que a tenha como bordo. A circulação é $\Gamma = \oint_C \mathbf{u}\cdot d\mathbf{l}$. O teorema de Stokes dá $\Gamma = \int_S \boldsymbol{\omega}\cdot\mathbf{n}\,dA$ para um campo de velocidades diferenciável. A convenção de sinal usa a regra da mão direita: sentido anti-horário no plano xy corresponde a fluxo positivo em z. A circulação é aditiva sobre laços adjacentes porque as arestas compartilhadas se cancelam. Para um campo de velocidades unívoco sobre uma superfície simplesmente conexa, um campo de vorticidade nula implica circulação nula. Em um domínio multiplamente conexo, como o exterior de um núcleo de vórtice, uma circulação não nula pode coexistir com vorticidade nula longe do furo.

## Dedução

Parametrize um contorno circular por $\mathbf{x}(\theta) = (r\cos\theta, r\sin\theta)$, de modo que $d\mathbf{l} = (-r\sin\theta, r\cos\theta)d\theta$ e $d\mathbf{l}$ tenha módulo $r\,d\theta$ na direção $\hat{\mathbf{e}}_\theta$. Então $\oint \mathbf{u}\cdot d\mathbf{l} = \int_0^{2\pi} v_\theta(r,\theta)r\,d\theta$. Para $v_\theta = ar + b/r$, a integração dá $2\pi r(ar + b/r) = 2\pi(a r^2 + b)$. Para um campo de vorticidade que depende apenas do raio, o elemento de área polar $dA = r\,dr\,d\theta$ dá $\int_0^{2\pi}\int_0^R \omega_z(r)r\,dr\,d\theta$. Para o retângulo, integrar ao longo dos lados horizontais dá $-a\,W H$ e os lados verticais dão $b\,W H$, cuja soma é $(b-a)WH$; isso coincide com o fluxo de vorticidade $\omega_z WH$.

## Exemplo resolvido

Um redemoinho plano tem $v_\theta = 0,5r + 2/r$ em m/s. Encontre sua circulação ao longo de $r = 2\text{ m}$ e compare com a circulação ao longo de um disco de raio $2\text{ m}$ com vorticidade $\omega_z = 2 + 0,5r^2\text{ s}^{-1}$.
1. Primeira circulação: $\Gamma = 2\pi(a r^2 + b) = 2\pi(0,5(4) + 2) = 8\pi = 25,13\text{ m}^2/\text{s}$.
2. Fluxo de vorticidade: $\Gamma = \pi a R^2 + (\pi/2)bR^4$ com $a = 2\text{ s}^{-1}$, $b = 0,5\text{ s}^{-1}\text{m}^{-2}$ e $R = 2\text{ m}$ dá $8\pi + 4\pi = 12\pi = 37,70\text{ m}^2/\text{s}$.
3. Verificação direta: o segundo campo tem $v_\theta = ar + br^3/2$, uma velocidade de redemoinho diferente, então as circulações diferentes refletem conteúdos de vorticidade diferentes dentro do laço.

## Contraexemplo

Considere um campo de cisalhamento $u = \gamma y$ e $v = 0$ com $\gamma > 0$. Um estudante que nota a velocidade horizontal paralela e conclui que a circulação é nula ao longo de um retângulo está enganado. A aresta superior corre a favor do escoamento e a aresta inferior corre contra ele, mas a aresta superior tem $u$ maior em $\gamma H$, então a circulação líquida é $-\gamma W H$, e não nula. Linhas de corrente retas não implicam circulação nula.

## Erro comum

Circulação e vorticidade são frequentemente confundidas entre si. A circulação é uma integral de linha escalar ao longo de um laço escolhido e depende do tamanho e da posição do laço; a vorticidade é um campo vetorial local. Um segundo erro é omitir o fator de raio ao converter $v_\theta$ em circulação: $\Gamma = \oint v_\theta r\,d\theta$, e não $\oint v_\theta\,d\theta$. Por fim, a orientação importa, então inverter o laço inverte o sinal de $\Gamma$.

## Conceitos relacionados

Esta aula se baseia em Campo de vorticidade e escoamento irrotacional e no teorema de Stokes para campos vetoriais. Ela fornece a base para o teorema da circulação de Kelvin e para o teorema da sustentação de Kutta-Joukowski.
