# Teorema de Lax-Milgram

O teorema de Lax-Milgram resolve equações variacionais $B(u,v)=f(v)$ para todo funcional linear limitado $f$ quando a forma sesquilinear $B$ é limitada e coerciva. A coercividade, e não a simetria, é a condição central e fornece uma cota de estabilidade e unicidade.

## Formas bilineares coercivas e o teorema

Seja $H$ um espaço de Hilbert real ou complexo e seja $B:H\times H\to\mathbb{F}$ uma forma sesquilinear que é limitada, $|B(u,v)|\le M\|u\|\|v\|$ para todos $u,v\in H$, e coerciva, ou seja, existe $\alpha>0$ com $\operatorname{Re}B(u,u)\ge\alpha\|u\|^2$ para todo $u\in H$.

## Teorema

Para todo funcional linear limitado $f\in H^*$ existe um único $u\in H$ com $B(u,v)=f(v)$ para todo $v\in H$, e $\|u\|\le\|f\|/\alpha$.

### Esboço da demonstração

**Esboço da demonstração:** para cada $u$, o funcional $v\mapsto B(u,v)$ é limitado, então a representação de Riesz fornece um único $Au\in H$ com $B(u,v)=\langle Au,v\rangle$. A aplicação $A$ é limitada, injetora e tem imagem fechada: a coercividade dá $\alpha\|u\|^2\le|B(u,u)|\le\|Au\|\|u\|$, logo $\|Au\|\ge\alpha\|u\|$. Se $w\perp\operatorname{ran}A$, então $B(w,w)=\langle Aw,w\rangle=0$ força $w=0$, então a imagem é densa; um subespaço fechado e denso é todo o $H$, portanto $A$ é invertível e $u=A^{-1}g$, onde $g$ representa $f$.

## Exemplo resolvido

Com $\|f\|=a=9$ e coercividade $\alpha=1/d$ com $d=7$, a cota de estabilidade é $a d=63$.

## Identidade de energia e o caso variacional simétrico

Para qualquer solução $u$ de $B(u,v)=f(v)$ para todo $v$, tomando $v=u$ obtém-se a **identidade de energia** $B(u,u)=f(u)$. Quando $B$ é simétrica e a valores reais, $u$ é o único minimizador do funcional $J(v)=\tfrac12 B(v,v)-f(v)$: expandindo $J(u+w)$ usando a simetria obtém-se $J(u+w)=J(u)+\tfrac12 B(w,w)\ge J(u)$ pela coercividade. Em $\mathbb{R}$ tome $B(u,v)=c u v$ com $c=7>0$ e $f(v)=b v$ com $b=25$. A equação $c u v=b v$ para todo $v$ dá $u=b/c=25/7$. A energia é $B(u,u)=c u^2=b^2/c=625/7=89,2857\ldots$, que arredonda para 89,29. A identidade de energia vale mesmo sem simetria, mas a interpretação como minimização exige simetria para que $B(u,w)=B(w,u)$ e os termos cruzados se cancelem.

## Sistemas diagonais em dimensão finita

Quando $H=\mathbb{R}^2$ com o produto interno euclidiano e $B(u,v)=u^T A v$ para uma matriz simétrica definida positiva $A$, a solução de Lax-Milgram de $B(u,v)=f(v)$ para todo $v$ é simplesmente $u=A^{-1}f$. Para a matriz diagonal $A=\operatorname{diag}(a,d)$ com $a=4$ e $d=7$, e lado direito $f=(r,s)=(12,28)$, a solução é $u=(r/a,s/d)=(3,4)$, cuja soma das componentes é 7. A coercividade vale com $\alpha=\min(a,d)=4>0$ e a limitação com $M=\max(a,d)=7$. A forma matricial mostra por que a simetria é conveniente, mas não necessária: uma matriz coerciva não simétrica também fornece solução única, embora o funcional variacional tenha parte quadrática não simétrica. A cota de estabilidade diz que a aplicação $f\mapsto u$ é a inversa linear limitada do operador de Riesz com norma no máximo $1/\alpha$.

## Contraexemplo

Em $\mathbb{R}^2$, seja $B(u,v)=u_1v_1$, então $B$ é limitada e satisfaz $B(u,u)=u_1^2\ge0$. Ela não é coerciva porque $\alpha=0$ é a melhor constante: tomando $u=(0,1)$ obtém-se $B(u,u)=0$ enquanto $\|u\|=1$. Para o funcional limitado $f(v)=v_2$, a equação $B(u,v)=f(v)$ exigiria $u_1v_1=v_2$ para todo $v=(v_1,v_2)$, o que é impossível. Isso mostra que a limitação sozinha não garante existência nem unicidade; a constante de coercividade positiva $\alpha>0$ é essencial.

### Erro comum

Supor que a simetria é necessária para Lax-Milgram, ou esquecer de verificar a coercividade e a limitação na norma correta do espaço de Hilbert. A simetria é necessária apenas para a caracterização variacional como minimizador de um funcional de energia; a existência e a unicidade valem para formas coercivas não simétricas. Além disso, a estimativa $\|u\|\le\|f\|/\alpha$ usa $\operatorname{Re}B(u,u)$, então para formas complexas é preciso manter a parte real.

## Conceitos relacionados

Esta aula se apoia em espaços de Sobolev em domínios e no teorema da representação de Riesz. Ela prepara soluções fracas de equações elípticas, métodos de Galerkin e a teoria de semigrupos de Hille-Yosida.
