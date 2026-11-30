// 판별 테스트용 본문 텍스트. 실제 블로그 글을 복사하지 않고 흔한 표기 방식을 흉내 내 직접 쓴 예시다.

export interface TextFixture {
  name: string;
  text: string;
  urls: string[];
}

export const SPONSORED: TextFixture[] = [
  {
    name: "원고료 문구가 글 끝에 있음",
    text: "파스타가 정말 맛있었어요. 재방문 의사 있습니다!\n\n본 포스팅은 업체로부터 소정의 원고료를 받아 솔직하게 작성되었습니다.",
    urls: [],
  },
  {
    name: "문구 중간에 줄바꿈",
    text: "피부가 촉촉해졌어요.\n이 글은 브랜드로부터 제품을\n제공받아 작성한 후기입니다.",
    urls: [],
  },
  {
    name: "체험단 언급",
    text: "○○ 체험단으로 선정되어 다녀온 필라테스 1회 체험 후기예요.",
    urls: [],
  },
  {
    name: "글자 사이 띄어쓰기 변형",
    text: "치과 상담 후기입니다. 협 찬 을  받 아 작성했으며 진료는 개인차가 있어요.",
    urls: [],
  },
  {
    name: "문구 없이 체험단 배너 이미지만 있음",
    text: "골목 안쪽에 있는 작은 식당인데 돈카츠가 두툼했어요. 웨이팅은 20분 정도였습니다.",
    urls: [
      "https://mblogthumb-phinf.pstatic.net/sample/photo1.jpg",
      "https://d3i7y4ugnppb9p.cloudfront.net/contract/track/00000000-0000-0000-0000-000000000000/banner-small.png",
    ],
  },
];

export const NORMAL: TextFixture[] = [
  {
    name: "직접 사서 쓴 후기",
    text: "제 돈 주고 산 청소기 3개월 사용기입니다. 흡입력은 좋은데 배터리가 아쉬워요.",
    urls: ["https://mblogthumb-phinf.pstatic.net/sample/photo2.jpg"],
  },
  {
    name: "'체험'만 있고 '체험단'은 없음",
    text: "도자기 공방 원데이 클래스 체험 후기! 물레 체험이 생각보다 어려웠어요.",
    urls: [],
  },
  {
    name: "'광고 아님'이라고 쓴 글",
    text: "광고 아님 주의. 그냥 좋아서 쓰는 동네 빵집 추천입니다.",
    urls: [],
  },
  {
    name: "원고 이야기지만 협찬 아님",
    text: "오늘은 회사 원고 마감이라 야근했다. 퇴근길에 들른 국밥집이 위로가 됐다.",
    urls: [],
  },
  {
    name: "다른 블로그·지도 링크만 있음",
    text: "위치는 아래 지도를 참고하세요. 주차는 건물 뒤편에 2대 가능합니다.",
    urls: ["https://map.naver.com/p/entry/place/0000", "https://blog.naver.com/someone/100000000"],
  },
];
